package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var (
	packageRE        = regexp.MustCompile(`\bpackage\s+([A-Za-z0-9_.]+)\s*;`)
	goPackageRE      = regexp.MustCompile(`\boption\s+go_package\s*=\s*"([^"]+)"\s*;`)
	serviceHeaderRE  = regexp.MustCompile(`\bservice\s+([A-Za-z_][A-Za-z0-9_]*)\s*\{`)
	rpcSignatureRE   = regexp.MustCompile(`\brpc\s+([A-Za-z_][A-Za-z0-9_]*)\s*\(\s*(stream\s+)?([.\w]+)\s*\)\s*returns\s*\(\s*(stream\s+)?([.\w]+)\s*\)`)
	httpVerbRE       = regexp.MustCompile(`\b(get|post|put|delete|patch)\s*:\s*"([^"]+)"`)
	httpBodyRE       = regexp.MustCompile(`\bbody\s*:\s*"([^"]+)"`)
	httpCustomKindRE = regexp.MustCompile(`\bkind\s*:\s*"([^"]+)"`)
	httpCustomPathRE = regexp.MustCompile(`\bpath\s*:\s*"([^"]+)"`)
	messageHeaderRE  = regexp.MustCompile(`\bmessage\s+([A-Za-z_][A-Za-z0-9_]*)\s*\{`)
	fieldRE          = regexp.MustCompile(`^\s*(repeated\s+)?(map<[^>]+>|[.\w]+)\s+([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(\d+)`)
)

type ProtoData struct {
	Path                string
	Dir                 string
	RelDir              string
	Base                string
	Name                string
	Package             string
	GoPackage           string
	GoPackageName       string
	GoPackageImportPath string
	Services            []ServiceData
	HasServiceMethods   bool
	Messages            []MessageData
	HasTimeField        bool
}

type ServiceData struct {
	Name    string
	Comment string
	Methods []MethodData
}

type MethodData struct {
	Name             string
	Comment          string
	RequestType      string
	RequestTypeName  string
	ResponseType     string
	ResponseTypeName string
	ClientStreaming  bool
	ServerStreaming  bool
	HTTPMethod       string
	HTTPPath         string
	HTTPBody         string
}

type MessageData struct {
	Name      string
	TableName string
	Fields    []FieldData
}

type FieldData struct {
	Name         string
	GoName       string
	ColumnName   string
	Type         string
	TypeName     string
	GoType       string
	Number       int
	Repeated     bool
	IsMap        bool
	MapKeyType   string
	MapValueType string
}

func ParseProtoData(protoPath string) (ProtoData, error) {
	return parseProtoData(".", protoPath)
}

func parseProtoData(businessDir, protoPath string) (ProtoData, error) {
	content, err := os.ReadFile(protoPath)
	if err != nil {
		return ProtoData{}, fmt.Errorf("read proto file %q: %w", protoPath, err)
	}

	raw := string(content)
	cleaned := stripProtoComments(raw)
	layoutPath := layoutPathForProto(businessDir, protoPath)
	data := ProtoData{
		Path:   filepath.Clean(protoPath),
		Dir:    filepath.Dir(layoutPath),
		RelDir: filepath.Dir(layoutPath),
		Base:   filepath.Base(layoutPath),
		Name:   strings.TrimSuffix(filepath.Base(layoutPath), filepath.Ext(layoutPath)),
	}
	if data.RelDir == "." {
		data.RelDir = ""
	}

	if match := packageRE.FindStringSubmatch(cleaned); len(match) == 2 {
		data.Package = match[1]
	}
	if match := goPackageRE.FindStringSubmatch(cleaned); len(match) == 2 {
		data.GoPackage = match[1]
	}

	importPath, packageName := splitGoPackage(data.GoPackage)
	data.GoPackageImportPath = importPath
	data.GoPackageName = deriveGoPackageName(packageName, data.Package, data.Name)

	services, err := parseServices(raw)
	if err != nil {
		return data, fmt.Errorf("parse services in %q: %w", protoPath, err)
	}
	data.Services = services
	for _, service := range services {
		if len(service.Methods) > 0 {
			data.HasServiceMethods = true
			break
		}
	}

	messages, hasTimeField, err := parseMessages(cleaned)
	if err != nil {
		return data, fmt.Errorf("parse messages in %q: %w", protoPath, err)
	}
	data.Messages = messages
	data.HasTimeField = hasTimeField

	return data, nil
}

func layoutPathForProto(businessDir, protoPath string) string {
	cleaned := filepath.Clean(protoPath)
	if !filepath.IsAbs(cleaned) {
		return cleaned
	}

	base := filepath.Clean(businessDir)
	if strings.TrimSpace(base) == "" {
		base = "."
	}

	absBase, err := filepath.Abs(base)
	if err == nil {
		if rel, err := filepath.Rel(absBase, cleaned); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return rel
		}
	}

	return filepath.Base(cleaned)
}

func splitGoPackage(value string) (string, string) {
	if value == "" {
		return "", ""
	}

	parts := strings.SplitN(strings.TrimSpace(value), ";", 2)
	if len(parts) == 2 {
		return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
	}
	if strings.Contains(parts[0], "/") {
		return parts[0], filepath.Base(parts[0])
	}
	return "", parts[0]
}

func deriveGoPackageName(goPackageName, protoPackage, fileName string) string {
	candidate := strings.TrimSpace(goPackageName)
	if candidate == "" && protoPackage != "" {
		segments := strings.Split(protoPackage, ".")
		candidate = segments[len(segments)-1]
	}
	if candidate == "" {
		candidate = fileName
	}

	var out strings.Builder
	for _, r := range candidate {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
			out.WriteRune(r)
			continue
		}
		out.WriteByte('_')
	}

	name := out.String()
	if name == "" {
		return "generated"
	}
	if unicode.IsDigit(rune(name[0])) {
		return "_" + name
	}

	return name
}

func parseServices(content string) ([]ServiceData, error) {
	services := make([]ServiceData, 0)
	searchFrom := 0

	for {
		loc := serviceHeaderRE.FindStringSubmatchIndex(content[searchFrom:])
		if loc == nil {
			return services, nil
		}

		openBrace := searchFrom + loc[1] - 1
		closeBrace, err := findMatchingBrace(content, openBrace)
		if err != nil {
			return nil, err
		}

		service := ServiceData{
			Name:    content[searchFrom+loc[2] : searchFrom+loc[3]],
			Comment: leadingLineComment(content, searchFrom+loc[0]),
		}
		service.Methods, err = parseRPCMethods(content[openBrace+1 : closeBrace])
		if err != nil {
			return nil, err
		}

		services = append(services, service)
		searchFrom = closeBrace + 1
	}
}

func parseRPCMethods(serviceBody string) ([]MethodData, error) {
	methods := make([]MethodData, 0)
	searchFrom := 0

	for {
		loc := rpcSignatureRE.FindStringSubmatchIndex(serviceBody[searchFrom:])
		if loc == nil {
			return methods, nil
		}

		method := MethodData{
			Name:            serviceBody[searchFrom+loc[2] : searchFrom+loc[3]],
			Comment:         leadingLineComment(serviceBody, searchFrom+loc[0]),
			ClientStreaming: loc[4] != -1,
			RequestType:     trimLeadingDot(serviceBody[searchFrom+loc[6] : searchFrom+loc[7]]),
			ServerStreaming: loc[8] != -1,
			ResponseType:    trimLeadingDot(serviceBody[searchFrom+loc[10] : searchFrom+loc[11]]),
		}
		method.RequestTypeName = lastTypeSegment(method.RequestType)
		method.ResponseTypeName = lastTypeSegment(method.ResponseType)

		methodEnd := searchFrom + loc[1]
		next, err := skipRPCBlock(serviceBody, methodEnd, &method)
		if err != nil {
			return nil, err
		}

		methods = append(methods, method)
		searchFrom = next
	}
}

func skipRPCBlock(serviceBody string, start int, method *MethodData) (int, error) {
	pos := skipSpace(serviceBody, start)
	if pos >= len(serviceBody) {
		return pos, nil
	}

	switch serviceBody[pos] {
	case ';':
		return pos + 1, nil
	case '{':
		closeBrace, err := findMatchingBrace(serviceBody, pos)
		if err != nil {
			return 0, err
		}
		parseHTTPAnnotation(serviceBody[pos+1:closeBrace], method)
		return closeBrace + 1, nil
	default:
		return pos, nil
	}
}

func parseHTTPAnnotation(block string, method *MethodData) {
	if match := httpVerbRE.FindStringSubmatch(block); len(match) == 3 {
		method.HTTPMethod = strings.ToUpper(match[1])
		method.HTTPPath = match[2]
	}
	if match := httpBodyRE.FindStringSubmatch(block); len(match) == 2 {
		method.HTTPBody = match[1]
	}
	if strings.Contains(block, "custom") {
		kind := httpCustomKindRE.FindStringSubmatch(block)
		path := httpCustomPathRE.FindStringSubmatch(block)
		if len(kind) == 2 {
			method.HTTPMethod = strings.ToUpper(kind[1])
		}
		if len(path) == 2 {
			method.HTTPPath = path[1]
		}
	}
}

func parseMessages(content string) ([]MessageData, bool, error) {
	messages := make([]MessageData, 0)
	hasTimeField := false
	searchFrom := 0

	for {
		loc := messageHeaderRE.FindStringSubmatchIndex(content[searchFrom:])
		if loc == nil {
			return messages, hasTimeField, nil
		}

		openBrace := searchFrom + loc[1] - 1
		closeBrace, err := findMatchingBrace(content, openBrace)
		if err != nil {
			return nil, false, err
		}

		message, timeField, err := parseMessage(
			content[searchFrom+loc[2]:searchFrom+loc[3]],
			content[openBrace+1:closeBrace],
		)
		if err != nil {
			return nil, false, err
		}

		messages = append(messages, message)
		hasTimeField = hasTimeField || timeField
		searchFrom = closeBrace + 1
	}
}

func parseMessage(name, body string) (MessageData, bool, error) {
	message := MessageData{
		Name:      name,
		TableName: toSnakeCase(name),
		Fields:    make([]FieldData, 0),
	}

	hasTimeField := false
	for _, line := range topLevelLines(body) {
		match := fieldRE.FindStringSubmatch(line)
		if len(match) != 5 {
			continue
		}

		number, err := strconv.Atoi(match[4])
		if err != nil {
			return MessageData{}, false, fmt.Errorf("invalid field number %q in message %q", match[4], name)
		}

		fieldType := strings.TrimSpace(match[2])
		field := FieldData{
			Name:       match[3],
			GoName:     toCamelCase(match[3]),
			ColumnName: toSnakeCase(match[3]),
			Type:       fieldType,
			TypeName:   lastTypeSegment(fieldType),
			Number:     number,
			Repeated:   strings.TrimSpace(match[1]) != "",
		}

		field.GoType, field.IsMap, field.MapKeyType, field.MapValueType, hasTimeField = protoFieldGoType(fieldType, field.Repeated, hasTimeField)
		message.Fields = append(message.Fields, field)
	}

	return message, hasTimeField, nil
}

func protoFieldGoType(fieldType string, repeated, hasTimeField bool) (goType string, isMap bool, mapKeyType string, mapValueType string, timeSeen bool) {
	fieldType = trimLeadingDot(fieldType)
	timeSeen = hasTimeField

	if strings.HasPrefix(fieldType, "map<") && strings.HasSuffix(fieldType, ">") {
		pair := strings.TrimSuffix(strings.TrimPrefix(fieldType, "map<"), ">")
		parts := strings.SplitN(pair, ",", 2)
		if len(parts) == 2 {
			keyType := strings.TrimSpace(parts[0])
			valueType := strings.TrimSpace(parts[1])
			goKey := scalarProtoTypeToGo(keyType)
			goValue, sawTime := singularProtoGoType(valueType)
			timeSeen = timeSeen || sawTime
			return fmt.Sprintf("map[%s]%s", goKey, goValue), true, goKey, goValue, timeSeen
		}
	}

	base, sawTime := singularProtoGoType(fieldType)
	timeSeen = timeSeen || sawTime
	if repeated {
		return "[]" + base, false, "", "", timeSeen
	}
	return base, false, "", "", timeSeen
}

func singularProtoGoType(fieldType string) (string, bool) {
	switch trimLeadingDot(fieldType) {
	case "double":
		return "float64", false
	case "float":
		return "float32", false
	case "int32", "sint32", "sfixed32":
		return "int32", false
	case "int64", "sint64", "sfixed64":
		return "int64", false
	case "uint32", "fixed32":
		return "uint32", false
	case "uint64", "fixed64":
		return "uint64", false
	case "bool":
		return "bool", false
	case "string":
		return "string", false
	case "bytes":
		return "[]byte", false
	case "google.protobuf.Timestamp":
		return "time.Time", true
	default:
		if scalar := scalarProtoTypeToGo(fieldType); scalar != "" && scalar != fieldType {
			return scalar, false
		}
		return "*" + lastTypeSegment(fieldType), false
	}
}

func scalarProtoTypeToGo(fieldType string) string {
	switch trimLeadingDot(fieldType) {
	case "double":
		return "float64"
	case "float":
		return "float32"
	case "int32", "sint32", "sfixed32":
		return "int32"
	case "int64", "sint64", "sfixed64":
		return "int64"
	case "uint32", "fixed32":
		return "uint32"
	case "uint64", "fixed64":
		return "uint64"
	case "bool":
		return "bool"
	case "string":
		return "string"
	case "bytes":
		return "[]byte"
	default:
		return trimLeadingDot(fieldType)
	}
}

func topLevelLines(body string) []string {
	lines := strings.Split(body, "\n")
	out := make([]string, 0, len(lines))
	depth := 0

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if depth == 0 && trimmed != "" {
			out = append(out, trimmed)
		}
		depth += strings.Count(line, "{")
		depth -= strings.Count(line, "}")
	}

	return out
}

func stripProtoComments(content string) string {
	var out strings.Builder
	out.Grow(len(content))

	inLineComment := false
	inBlockComment := false
	inString := false
	escaped := false

	for i := 0; i < len(content); i++ {
		ch := content[i]
		var next byte
		if i+1 < len(content) {
			next = content[i+1]
		}

		switch {
		case inLineComment:
			if ch == '\n' {
				inLineComment = false
				out.WriteByte(ch)
			}
		case inBlockComment:
			if ch == '*' && next == '/' {
				inBlockComment = false
				i++
			}
		case inString:
			out.WriteByte(ch)
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == '"' {
				inString = false
			}
		default:
			if ch == '"' {
				inString = true
				out.WriteByte(ch)
				continue
			}
			if ch == '/' && next == '/' {
				inLineComment = true
				i++
				continue
			}
			if ch == '/' && next == '*' {
				inBlockComment = true
				i++
				continue
			}
			out.WriteByte(ch)
		}
	}

	return out.String()
}

func findMatchingBrace(content string, open int) (int, error) {
	depth := 0
	inLineComment := false
	inBlockComment := false
	inString := false
	escaped := false

	for i := open; i < len(content); i++ {
		ch := content[i]
		var next byte
		if i+1 < len(content) {
			next = content[i+1]
		}

		switch {
		case inLineComment:
			if ch == '\n' {
				inLineComment = false
			}
			continue
		case inBlockComment:
			if ch == '*' && next == '/' {
				inBlockComment = false
				i++
			}
			continue
		case inString:
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == '"' {
				inString = false
			}
			continue
		default:
			switch {
			case ch == '"':
				inString = true
			case ch == '/' && next == '/':
				inLineComment = true
				i++
			case ch == '/' && next == '*':
				inBlockComment = true
				i++
			case ch == '{':
				depth++
			case ch == '}':
				depth--
				if depth == 0 {
					return i, nil
				}
			}
		}
	}

	return 0, fmt.Errorf("unmatched brace at offset %d", open)
}

func skipSpace(content string, start int) int {
	for start < len(content) && unicode.IsSpace(rune(content[start])) {
		start++
	}
	return start
}

func leadingLineComment(content string, start int) string {
	if start < 0 || start > len(content) {
		return ""
	}

	lineStart := strings.LastIndex(content[:start], "\n") + 1
	comments := make([]string, 0, 2)

	for lineStart > 0 {
		prevEnd := lineStart - 1
		if prevEnd > 0 && content[prevEnd-1] == '\r' {
			prevEnd--
		}

		prevStart := strings.LastIndex(content[:prevEnd], "\n") + 1
		line := strings.TrimSpace(content[prevStart:prevEnd])
		if line == "" {
			break
		}
		if !strings.HasPrefix(line, "//") {
			break
		}

		comments = append([]string{strings.TrimSpace(strings.TrimPrefix(line, "//"))}, comments...)
		lineStart = prevStart
	}

	return strings.Join(comments, " ")
}

func trimLeadingDot(value string) string {
	return strings.TrimPrefix(strings.TrimSpace(value), ".")
}

func lastTypeSegment(value string) string {
	value = trimLeadingDot(value)
	if idx := strings.LastIndex(value, "."); idx >= 0 {
		return value[idx+1:]
	}
	return value
}
