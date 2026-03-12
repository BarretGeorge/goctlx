package api

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"goctlx/internal/generator"
	builtintpl "goctlx/internal/generator/api/templates"
	"goctlx/internal/modelsql/util"
	"goctlx/internal/modelsql/util/stringx"
)

const (
	defaultHandlerTemplate = "handler.go.tpl"
	defaultLogicTemplate   = "logic.go.tpl"
	defaultRoutesTemplate  = "routes.go.tpl"
	defaultRouterTemplate  = "router.go.tpl"
	defaultSvcTemplate     = "service_context.go.tpl"
)

var pathParamRE = regexp.MustCompile(`\{([^{}]+)\}`)

type Options struct {
	ProtoPath    string
	OutputDir    string
	TemplatePath string
	DryRun       bool
}

type templateSet struct {
	handler string
	logic   string
	routes  string
	router  string
	svc     string
}

type packageLayout struct {
	ModulePath        string
	ModuleDir         string
	OutputDir         string
	OutputImportRoot  string
	GroupPackage      string
	RouterDir         string
	RouterPackage     string
	LogicImportPath   string
	HandlerImportPath string
	RouterImportPath  string
	ServiceCtxImport  string
}

type apiServiceData struct {
	Proto              generator.ProtoData
	Service            generator.ServiceData
	GroupPackage       string
	RouterPackage      string
	LogicName          string
	HandlerName        string
	LogicField         string
	LogicImportAlias   string
	LogicImportPath    string
	HandlerImportAlias string
	HandlerImportPath  string
	ServiceCtxImport   string
	ServiceBase        string
	ServiceBaseSnake   string
	ServiceFileBase    string
	ServiceComment     string
	Methods            []apiMethodData
}

type apiMethodData struct {
	Name             string
	Comment          string
	RequestTypeName  string
	ResponseTypeName string
	HTTPMethod       string
	HTTPMethodConst  string
	HTTPPath         string
	HTTPPattern      string
	PathParams       []string
	PathBindings     []pathBinding
}

type apiHandlerData struct {
	Proto            generator.ProtoData
	GroupPackage     string
	ServiceCtxImport string
	LogicImportAlias string
	LogicImportPath  string
	LogicName        string
	Method           apiMethodData
	UsesStrconv      bool
}

type pathBinding struct {
	Param   string
	GoField string
	GoType  string
}

type routerTemplateData struct {
	ServiceCtxImport string
	Imports          []routerImport
}

type routerImport struct {
	Alias         string
	Path          string
	RegisterFuncs []string
}

func Generate(opts Options) error {
	protoPath := filepath.Clean(strings.TrimSpace(opts.ProtoPath))
	outputDir := filepath.Clean(strings.TrimSpace(opts.OutputDir))
	if protoPath == "" {
		return errors.New("missing proto path")
	}
	if outputDir == "" {
		return errors.New("missing output dir")
	}

	proto, err := generator.ParseProtoData(protoPath)
	if err != nil {
		return err
	}
	if strings.TrimSpace(proto.GoPackageImportPath) == "" {
		return errors.New("proto option go_package must include an import path")
	}
	if countMethods(proto.Services) == 0 {
		return errors.New("no rpc methods found in proto")
	}

	layout, err := buildLayout(outputDir, proto)
	if err != nil {
		return err
	}

	templates, err := loadTemplates(strings.TrimSpace(opts.TemplatePath))
	if err != nil {
		return err
	}

	if !opts.DryRun {
		for _, dir := range []string{
			layout.RouterDir,
			filepath.Join(outputDir, "internal", "logic", layout.GroupPackage),
			filepath.Join(outputDir, "internal", "handler", layout.GroupPackage),
			filepath.Join(outputDir, "internal", "svc"),
		} {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}
		}
	}

	services := make([]apiServiceData, 0, len(proto.Services))
	for _, service := range proto.Services {
		serviceData := buildServiceData(proto, layout, service)
		services = append(services, serviceData)

		if opts.DryRun {
			continue
		}

		logicPath := filepath.Join(outputDir, "internal", "logic", layout.GroupPackage, serviceData.ServiceBaseSnake+"_logic.go")
		if err := util.With("api-logic").Parse(templates.logic).GoFmt(true).SaveTo(serviceData, logicPath, false); err != nil {
			return err
		}

		for _, method := range serviceData.Methods {
			handlerPath := filepath.Join(outputDir, "internal", "handler", layout.GroupPackage, stringx.From(method.Name).ToSnake()+"_handler.go")
			handlerData := apiHandlerData{
				Proto:            proto,
				GroupPackage:     layout.GroupPackage,
				ServiceCtxImport: layout.ServiceCtxImport,
				LogicImportAlias: serviceData.LogicImportAlias,
				LogicImportPath:  serviceData.LogicImportPath,
				LogicName:        serviceData.LogicName,
				Method:           method,
				UsesStrconv:      methodUsesStrconv(method),
			}
			if err := util.With("api-handler").Parse(templates.handler).GoFmt(true).SaveTo(handlerData, handlerPath, false); err != nil {
				return err
			}
		}

		routesPath := filepath.Join(layout.RouterDir, serviceData.ServiceFileBase+"_gen.go")
		if err := util.With("api-routes").Parse(templates.routes).GoFmt(true).SaveTo(serviceData, routesPath, false); err != nil {
			return err
		}
	}

	if opts.DryRun {
		return nil
	}

	svcPath := filepath.Join(outputDir, "internal", "svc", "service_context.go")
	if err := util.With("api-svc").Parse(templates.svc).GoFmt(true).SaveTo(map[string]string{}, svcPath, false); err != nil {
		return err
	}

	routerData := buildRouterData(layout, services)
	routerPath := filepath.Join(outputDir, "internal", "router", "router_gen.go")
	if err := util.With("api-router").Parse(templates.router).GoFmt(true).SaveTo(routerData, routerPath, false); err != nil {
		return err
	}

	return nil
}

func loadTemplates(path string) (templateSet, error) {
	out := templateSet{
		handler: builtintpl.MustRead(defaultHandlerTemplate),
		logic:   builtintpl.MustRead(defaultLogicTemplate),
		routes:  builtintpl.MustRead(defaultRoutesTemplate),
		router:  builtintpl.MustRead(defaultRouterTemplate),
		svc:     builtintpl.MustRead(defaultSvcTemplate),
	}

	if strings.TrimSpace(path) == "" {
		return out, nil
	}

	info, err := os.Stat(path)
	if err != nil {
		return templateSet{}, err
	}

	if !info.IsDir() {
		content, err := os.ReadFile(path)
		if err != nil {
			return templateSet{}, err
		}
		out.handler = string(content)
		return out, nil
	}

	for _, item := range []struct {
		name string
		dst  *string
	}{
		{name: defaultHandlerTemplate, dst: &out.handler},
		{name: defaultLogicTemplate, dst: &out.logic},
		{name: defaultRoutesTemplate, dst: &out.routes},
		{name: defaultRouterTemplate, dst: &out.router},
		{name: defaultSvcTemplate, dst: &out.svc},
	} {
		if text, err := readOptionalTemplate(filepath.Join(path, item.name)); err != nil {
			return templateSet{}, err
		} else if text != "" {
			*item.dst = text
		}
	}

	return out, nil
}

func readOptionalTemplate(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err == nil {
		return string(content), nil
	}
	if os.IsNotExist(err) {
		return "", nil
	}
	return "", fmt.Errorf("read template %q: %w", path, err)
}

func buildLayout(outputDir string, proto generator.ProtoData) (packageLayout, error) {
	modulePath, moduleDir, err := findModule(filepath.Clean(outputDir))
	if err != nil {
		return packageLayout{}, err
	}

	relOutput, err := filepath.Rel(moduleDir, filepath.Clean(outputDir))
	if err != nil {
		return packageLayout{}, err
	}
	if relOutput == "." {
		relOutput = ""
	}

	importRoot := modulePath
	if relOutput != "" {
		importRoot = modulePath + "/" + filepath.ToSlash(relOutput)
	}

	groupPackage, routerDirName, routerPackage := deriveProtoPackages(proto)
	routerDir := filepath.Join(outputDir, "internal", "router", filepath.FromSlash(routerDirName))

	return packageLayout{
		ModulePath:        modulePath,
		ModuleDir:         moduleDir,
		OutputDir:         outputDir,
		OutputImportRoot:  importRoot,
		GroupPackage:      groupPackage,
		RouterDir:         routerDir,
		RouterPackage:     routerPackage,
		LogicImportPath:   importRoot + "/internal/logic/" + groupPackage,
		HandlerImportPath: importRoot + "/internal/handler/" + groupPackage,
		RouterImportPath:  importRoot + "/internal/router/" + filepath.ToSlash(routerDirName),
		ServiceCtxImport:  importRoot + "/internal/svc",
	}, nil
}

func deriveProtoPackages(proto generator.ProtoData) (groupPackage, routerDir, routerPackage string) {
	source := strings.TrimSpace(proto.GoPackageImportPath)
	if source == "" {
		source = strings.ReplaceAll(strings.TrimSpace(proto.Package), ".", "/")
	}

	parts := splitNonEmpty(source, "/")
	if len(parts) >= 2 {
		groupPackage = sanitizePackage(parts[len(parts)-2] + parts[len(parts)-1])
		routerDir = filepath.ToSlash(filepath.Join(parts[len(parts)-2], parts[len(parts)-1]))
		routerPackage = sanitizePackage(parts[len(parts)-1])
		return
	}

	if len(parts) == 1 {
		groupPackage = sanitizePackage(parts[0])
		routerDir = parts[0]
		routerPackage = sanitizePackage(parts[0])
		return
	}

	groupPackage = "api"
	routerDir = "api"
	routerPackage = "api"
	return
}

func sanitizePackage(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "api"
	}

	var out strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
			out.WriteRune(r)
		case r >= 'A' && r <= 'Z':
			out.WriteRune(r + ('a' - 'A'))
		case r >= '0' && r <= '9':
			out.WriteRune(r)
		case r == '_':
			out.WriteRune(r)
		}
	}

	if out.Len() == 0 {
		return "api"
	}
	return out.String()
}

func buildServiceData(proto generator.ProtoData, layout packageLayout, service generator.ServiceData) apiServiceData {
	base := stripServiceSuffix(service.Name)
	baseSnake := stringx.From(base).ToSnake()
	messageMap := make(map[string]generator.MessageData, len(proto.Messages))
	for _, message := range proto.Messages {
		messageMap[message.Name] = message
	}
	methods := make([]apiMethodData, 0, len(service.Methods))
	for _, method := range service.Methods {
		httpMethod := strings.TrimSpace(method.HTTPMethod)
		if httpMethod == "" {
			httpMethod = "POST"
		}

		httpPath := strings.TrimSpace(method.HTTPPath)
		if httpPath == "" {
			httpPath = defaultHTTPPath(base, method.Name)
		}

		pathParams := extractPathParams(httpPath)
		pathBindings := buildPathBindings(pathParams, messageMap[method.RequestTypeName])
		methods = append(methods, apiMethodData{
			Name:             method.Name,
			Comment:          firstNonEmpty(method.Comment, service.Comment),
			RequestTypeName:  method.RequestTypeName,
			ResponseTypeName: method.ResponseTypeName,
			HTTPMethod:       httpMethod,
			HTTPMethodConst:  httpMethodConst(httpMethod),
			HTTPPath:         httpPath,
			HTTPPattern:      httpMethod + " " + httpPath,
			PathParams:       pathParams,
			PathBindings:     pathBindings,
		})
	}

	return apiServiceData{
		Proto:              proto,
		Service:            service,
		GroupPackage:       layout.GroupPackage,
		RouterPackage:      layout.RouterPackage,
		LogicName:          base + "Logic",
		HandlerName:        base + "Handler",
		LogicField:         stringx.From(base).Untitle() + "Logic",
		LogicImportAlias:   layout.GroupPackage,
		LogicImportPath:    layout.LogicImportPath,
		HandlerImportAlias: layout.GroupPackage,
		HandlerImportPath:  layout.HandlerImportPath,
		ServiceCtxImport:   layout.ServiceCtxImport,
		ServiceBase:        base,
		ServiceBaseSnake:   baseSnake,
		ServiceFileBase:    stringx.From(service.Name).ToSnake(),
		ServiceComment:     service.Comment,
		Methods:            methods,
	}
}

func buildRouterData(layout packageLayout, services []apiServiceData) routerTemplateData {
	item := routerImport{
		Alias:         layout.RouterPackage,
		Path:          layout.RouterImportPath,
		RegisterFuncs: make([]string, 0, len(services)),
	}
	for _, service := range services {
		item.RegisterFuncs = append(item.RegisterFuncs, "Register"+service.Service.Name+"GenHandlers")
	}

	return routerTemplateData{
		ServiceCtxImport: layout.ServiceCtxImport,
		Imports:          []routerImport{item},
	}
}

func stripServiceSuffix(name string) string {
	if strings.HasSuffix(name, "Service") && len(name) > len("Service") {
		return strings.TrimSuffix(name, "Service")
	}
	return name
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func defaultHTTPPath(serviceBase, methodName string) string {
	return "/" + stringx.From(serviceBase).ToSnake() + "/" + stringx.From(methodName).ToSnake()
}

func httpMethodConst(method string) string {
	switch strings.ToUpper(strings.TrimSpace(method)) {
	case "GET":
		return "http.MethodGet"
	case "POST":
		return "http.MethodPost"
	case "PUT":
		return "http.MethodPut"
	case "DELETE":
		return "http.MethodDelete"
	case "PATCH":
		return "http.MethodPatch"
	case "HEAD":
		return "http.MethodHead"
	case "OPTIONS":
		return "http.MethodOptions"
	default:
		return "http.MethodPost"
	}
}

func extractPathParams(path string) []string {
	matches := pathParamRE.FindAllStringSubmatch(path, -1)
	out := make([]string, 0, len(matches))
	for _, match := range matches {
		if len(match) == 2 {
			out = append(out, match[1])
		}
	}
	return out
}

func buildPathBindings(pathParams []string, message generator.MessageData) []pathBinding {
	if len(pathParams) == 0 || len(message.Fields) == 0 {
		return nil
	}

	fieldMap := make(map[string]generator.FieldData, len(message.Fields))
	for _, field := range message.Fields {
		fieldMap[field.Name] = field
		fieldMap[field.ColumnName] = field
	}

	out := make([]pathBinding, 0, len(pathParams))
	for _, param := range pathParams {
		field, ok := fieldMap[param]
		if !ok {
			out = append(out, pathBinding{Param: param})
			continue
		}
		out = append(out, pathBinding{
			Param:   param,
			GoField: field.GoName,
			GoType:  field.GoType,
		})
	}
	return out
}

func methodUsesStrconv(method apiMethodData) bool {
	for _, binding := range method.PathBindings {
		if binding.GoType != "" && binding.GoType != "string" {
			return true
		}
	}
	return false
}

func countMethods(services []generator.ServiceData) int {
	total := 0
	for _, service := range services {
		total += len(service.Methods)
	}
	return total
}

func findModule(start string) (modulePath, moduleDir string, err error) {
	dir := filepath.Clean(start)
	for {
		goMod := filepath.Join(dir, "go.mod")
		if _, statErr := os.Stat(goMod); statErr == nil {
			modulePath, err = readModulePath(goMod)
			if err != nil {
				return "", "", err
			}
			return modulePath, dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", "", errors.New("output dir must be inside a Go module")
		}
		dir = parent
	}
}

func readModulePath(goMod string) (string, error) {
	file, err := os.Open(goMod)
	if err != nil {
		return "", err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "module ") {
			continue
		}
		modulePath := strings.TrimSpace(strings.TrimPrefix(line, "module "))
		if modulePath == "" {
			break
		}
		return modulePath, nil
	}

	if err := scanner.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("module path not found in %s", goMod)
}

func splitNonEmpty(value, sep string) []string {
	raw := strings.Split(value, sep)
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		item = strings.TrimSpace(item)
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}
