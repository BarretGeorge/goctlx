package service

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"goctlx/internal/generator"
	builtintpl "goctlx/internal/generator/service/templates"
	"goctlx/internal/modelsql/util"
	"goctlx/internal/modelsql/util/stringx"
)

const (
	defaultLogicSuffix     = "_logic.go"
	defaultLogicTemplate   = "logic.go.tpl"
	defaultServiceTemplate = "grpc_service.go.tpl"
)

type Options struct {
	ProtoPath    string
	OutputDir    string
	TemplatePath string
	Suffix       string
	DryRun       bool
}

type OutputData struct {
	Path    string
	Dir     string
	Base    string
	Name    string
	Package string
}

type TemplateData struct {
	Proto   generator.ProtoData
	Service generator.ServiceData
	Method  generator.MethodData
	Output  OutputData
}

type templateSet struct {
	logicText   string
	serviceText string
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

	methods := countMethods(proto.Services)
	if methods == 0 {
		return errors.New("no rpc methods found in proto")
	}

	templates, err := loadTemplates(strings.TrimSpace(opts.TemplatePath))
	if err != nil {
		return err
	}

	if !opts.DryRun {
		if err := os.MkdirAll(outputDir, 0o755); err != nil {
			return err
		}
	}

	suffix := strings.TrimSpace(opts.Suffix)
	if suffix == "" {
		suffix = defaultLogicSuffix
	}

	outputPackage := derivePackageName(outputDir)
	for _, service := range proto.Services {
		serviceBase := stringx.From(service.Name).ToSnake() + ".go"
		serviceOutput := filepath.Join(outputDir, serviceBase)
		serviceData := TemplateData{
			Proto:   proto,
			Service: service,
			Output: OutputData{
				Path:    serviceOutput,
				Dir:     outputDir,
				Base:    serviceBase,
				Name:    strings.TrimSuffix(serviceBase, filepath.Ext(serviceBase)),
				Package: outputPackage,
			},
		}

		if !opts.DryRun {
			if err := util.With("service").Parse(templates.serviceText).GoFmt(true).SaveTo(serviceData, serviceOutput, false); err != nil {
				return err
			}
		}

		for _, method := range service.Methods {
			base := stringx.From(method.Name).ToSnake() + suffix
			output := filepath.Join(outputDir, base)

			data := TemplateData{
				Proto:   proto,
				Service: service,
				Method:  method,
				Output: OutputData{
					Path:    output,
					Dir:     outputDir,
					Base:    base,
					Name:    strings.TrimSuffix(base, filepath.Ext(base)),
					Package: outputPackage,
				},
			}

			if !opts.DryRun {
				if err := util.With("service-logic").Parse(templates.logicText).GoFmt(true).SaveTo(data, output, false); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func loadTemplates(path string) (templateSet, error) {
	out := templateSet{
		logicText:   builtintpl.MustRead(defaultLogicTemplate),
		serviceText: builtintpl.MustRead(defaultServiceTemplate),
	}

	if strings.TrimSpace(path) == "" {
		return out, nil
	}

	info, err := os.Stat(path)
	if err != nil {
		return templateSet{}, err
	}

	if info.IsDir() {
		if text, err := readOptionalTemplate(filepath.Join(path, defaultLogicTemplate)); err != nil {
			return templateSet{}, err
		} else if text != "" {
			out.logicText = text
		}
		if text, err := readOptionalTemplate(filepath.Join(path, defaultServiceTemplate)); err != nil {
			return templateSet{}, err
		} else if text != "" {
			out.serviceText = text
		}
		return out, nil
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return templateSet{}, err
	}

	switch filepath.Base(path) {
	case defaultServiceTemplate:
		out.serviceText = string(content)
	default:
		out.logicText = string(content)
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

func countMethods(services []generator.ServiceData) int {
	total := 0
	for _, service := range services {
		total += len(service.Methods)
	}
	return total
}

func derivePackageName(dir string) string {
	name := strings.TrimSpace(filepath.Base(dir))
	if name == "" || name == "." || name == string(filepath.Separator) {
		name = "service"
	}

	var out strings.Builder
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
			out.WriteRune(unicode.ToLower(r))
			continue
		}
		out.WriteByte('_')
	}

	value := out.String()
	if value == "" {
		return "service"
	}
	if unicode.IsDigit(rune(value[0])) {
		return "_" + value
	}

	return value
}
