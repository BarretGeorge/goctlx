package generator

import (
	"bytes"
	"embed"
	"fmt"
	"go/format"
	"io"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"unicode"
)

//go:embed api/templates/*.tpl service/templates/*.tpl model/sql/templates/*.tpl
var builtinTemplateFS embed.FS

type TemplateRenderData struct {
	Target TargetTemplateData
	Proto  ProtoData
	Output OutputTemplateData
}

type TargetTemplateData struct {
	Kind         string
	TemplatePath string
	OutDir       string
	Suffix       string
}

type OutputTemplateData struct {
	Path    string
	Dir     string
	Base    string
	Name    string
	Package string
}

func renderTemplateTargets(opts Options, stdout io.Writer) error {
	for _, target := range selectedTemplateTargets(opts) {
		if err := renderTemplateTarget(opts, target, stdout); err != nil {
			return err
		}
	}

	return nil
}

func renderTemplateTarget(opts Options, target TargetKind, stdout io.Writer) error {
	def, _ := lookupTarget(target)
	templatePath := resolveTemplatePath(opts, target)
	tmpl, err := loadTemplate(templatePath, def.DefaultTmpl, def.BuiltinTmpl)
	if err != nil {
		return err
	}

	outDir := resolveOutputDir(opts, target)
	suffix := resolveSuffix(opts, target)

	for _, protoPath := range opts.Protos {
		data, err := buildTemplateRenderData(opts.BusinessDir, protoPath, target, templatePath, outDir, suffix)
		if err != nil {
			return err
		}
		if target == TargetService {
			if err := requireProtoImportPath(data.Proto, target); err != nil {
				return err
			}
		}

		if opts.DryRun {
			fmt.Fprintf(stdout, "render %s template %s -> %s\n", target, templatePath, data.Output.Path)
			continue
		}

		rendered, err := executeTemplate(tmpl, data)
		if err != nil {
			return fmt.Errorf("render template %q for %q: %w", templatePath, protoPath, err)
		}
		if err := os.MkdirAll(filepath.Dir(data.Output.Path), 0o755); err != nil {
			return fmt.Errorf("create output directory for %q: %w", data.Output.Path, err)
		}
		if err := os.WriteFile(data.Output.Path, rendered, 0o644); err != nil {
			return fmt.Errorf("write rendered file %q: %w", data.Output.Path, err)
		}

		fmt.Fprintf(stdout, "rendered %s scaffold for %s -> %s\n", target, protoPath, data.Output.Path)
	}

	return nil
}

func loadTemplate(path, defaultName, builtinPath string) (*template.Template, error) {
	baseName := defaultName
	if strings.TrimSpace(path) != "" {
		baseName = filepath.Base(path)
	}

	tmpl := template.New(baseName).
		Funcs(templateFuncMap()).
		Option("missingkey=error")

	if strings.TrimSpace(path) != "" {
		parsed, err := tmpl.ParseFiles(path)
		if err != nil {
			return nil, fmt.Errorf("parse template %q: %w", path, err)
		}
		return parsed, nil
	}

	content, err := builtinTemplateFS.ReadFile(builtinPath)
	if err != nil {
		return nil, fmt.Errorf("read built-in template %q: %w", builtinPath, err)
	}

	parsed, err := tmpl.Parse(string(content))
	if err != nil {
		return nil, fmt.Errorf("parse built-in template %q: %w", defaultName, err)
	}
	return parsed, nil
}

func executeTemplate(tmpl *template.Template, data TemplateRenderData) ([]byte, error) {
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, err
	}

	content := buf.Bytes()
	if strings.HasSuffix(data.Output.Path, ".go") {
		formatted, err := format.Source(content)
		if err != nil {
			return nil, fmt.Errorf("format Go source: %w", err)
		}
		content = formatted
	}

	return content, nil
}

func buildTemplateRenderData(businessDir, protoPath string, target TargetKind, templatePath, outDir, suffix string) (TemplateRenderData, error) {
	protoData, err := parseProtoData(businessDir, protoPath)
	if err != nil {
		return TemplateRenderData{}, err
	}

	outputPath := buildTemplateOutputPath(businessDir, outDir, protoPath, suffix)
	outputBase := filepath.Base(outputPath)
	outputDir := filepath.Dir(outputPath)

	return TemplateRenderData{
		Target: TargetTemplateData{
			Kind:         string(target),
			TemplatePath: templatePath,
			OutDir:       outDir,
			Suffix:       suffix,
		},
		Proto: protoData,
		Output: OutputTemplateData{
			Path:    outputPath,
			Dir:     outputDir,
			Base:    outputBase,
			Name:    strings.TrimSuffix(outputBase, filepath.Ext(outputBase)),
			Package: derivePackageName(outputDir, target),
		},
	}, nil
}

func buildTemplateOutputPath(businessDir, outDir, protoPath, suffix string) string {
	layoutPath := layoutPathForProto(businessDir, protoPath)
	dir := filepath.Dir(layoutPath)
	base := strings.TrimSuffix(filepath.Base(layoutPath), filepath.Ext(layoutPath)) + suffix
	if dir == "." {
		return filepath.Join(outDir, base)
	}
	return filepath.Join(outDir, dir, base)
}

func derivePackageName(outputDir string, target TargetKind) string {
	name := filepath.Base(outputDir)
	if name == "." || name == string(filepath.Separator) {
		name = string(target)
	}
	return sanitizeIdentifier(name, string(target))
}

func templateFuncMap() template.FuncMap {
	return template.FuncMap{
		"snake":      toSnakeCase,
		"camel":      toCamelCase,
		"lowerCamel": toLowerCamelCase,
		"last":       lastTypeSegment,
	}
}

func sanitizeIdentifier(value, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		value = fallback
	}

	var out strings.Builder
	for _, r := range value {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
			out.WriteRune(unicode.ToLower(r))
			continue
		}
		out.WriteByte('_')
	}

	name := out.String()
	if name == "" {
		name = fallback
	}
	if unicode.IsDigit(rune(name[0])) {
		name = "_" + name
	}

	return name
}

func toSnakeCase(value string) string {
	if value == "" {
		return ""
	}

	var out []rune
	var prev rune
	for i, r := range value {
		if unicode.IsUpper(r) {
			if i > 0 && (unicode.IsLower(prev) || unicode.IsDigit(prev)) {
				out = append(out, '_')
			}
			out = append(out, unicode.ToLower(r))
		} else {
			if r == '-' || r == ' ' || r == '.' {
				out = append(out, '_')
			} else {
				out = append(out, r)
			}
		}
		prev = r
	}

	return string(out)
}

func toCamelCase(value string) string {
	if value == "" {
		return ""
	}

	parts := strings.FieldsFunc(value, func(r rune) bool {
		return r == '_' || r == '-' || r == ' ' || r == '.'
	})

	var out strings.Builder
	for _, part := range parts {
		if part == "" {
			continue
		}
		runes := []rune(strings.ToLower(part))
		runes[0] = unicode.ToUpper(runes[0])
		out.WriteString(string(runes))
	}

	return out.String()
}

func toLowerCamelCase(value string) string {
	camel := toCamelCase(value)
	if camel == "" {
		return ""
	}

	runes := []rune(camel)
	runes[0] = unicode.ToLower(runes[0])
	return string(runes)
}
