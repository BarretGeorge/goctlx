package project

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	apitpl "goctlx/internal/generator/project/api/templates"
	servicetpl "goctlx/internal/generator/project/service/templates"
	"goctlx/internal/modelsql/util"
)

type Kind string

const (
	KindAPI     Kind = "api"
	KindService Kind = "service"
)

type Options struct {
	Kind      Kind
	OutputDir string
	Module    string
	App       string
	DryRun    bool
}

type templateFile struct {
	Path  string
	Text  string
	GoFmt bool
}

type templateData struct {
	App            string
	ModulePath     string
	ImportRootPath string
}

func Generate(opts Options) error {
	kind := Kind(strings.TrimSpace(string(opts.Kind)))
	outputDir := filepath.Clean(strings.TrimSpace(opts.OutputDir))
	if outputDir == "" {
		return errors.New("missing output dir")
	}
	if kind != KindAPI && kind != KindService {
		return fmt.Errorf("unsupported project kind %q", kind)
	}

	modulePath, importRoot, createGoMod, err := resolveImportRoot(outputDir, strings.TrimSpace(opts.Module))
	if err != nil {
		return err
	}

	app := strings.TrimSpace(opts.App)
	if app == "" {
		app = filepath.Base(outputDir)
	}
	if app == "." || app == string(filepath.Separator) || app == "" {
		return errors.New("unable to derive app name from output dir")
	}

	data := templateData{
		App:            app,
		ModulePath:     modulePath,
		ImportRootPath: importRoot,
	}

	files, err := buildFiles(kind, data, createGoMod)
	if err != nil {
		return err
	}

	if opts.DryRun {
		return nil
	}

	for _, file := range files {
		fullPath := filepath.Join(outputDir, filepath.FromSlash(file.Path))
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			return err
		}
		if err := util.With(string(kind)+"-project").Parse(file.Text).GoFmt(file.GoFmt).SaveTo(data, fullPath, false); err != nil {
			return err
		}
	}

	return nil
}

func buildFiles(kind Kind, _ templateData, createGoMod bool) ([]templateFile, error) {
	files := make([]templateFile, 0, 6)
	if createGoMod {
		files = append(files, templateFile{
			Path:  "go.mod",
			Text:  goModTemplate,
			GoFmt: false,
		})
	}

	switch kind {
	case KindAPI:
		files = append(files,
			templateFile{Path: "main.go", Text: apitpl.MustRead("main.go.tpl"), GoFmt: true},
			templateFile{Path: "etc/conf.yaml", Text: apitpl.MustRead("conf.yaml.tpl"), GoFmt: false},
			templateFile{Path: "internal/config/config.go", Text: apitpl.MustRead("config.go.tpl"), GoFmt: true},
			templateFile{Path: "internal/svc/service_context.go", Text: apitpl.MustRead("service_context.go.tpl"), GoFmt: true},
			templateFile{Path: "internal/router/router_gen.go", Text: apitpl.MustRead("router.go.tpl"), GoFmt: true},
		)
	case KindService:
		files = append(files,
			templateFile{Path: "main.go", Text: servicetpl.MustRead("main.go.tpl"), GoFmt: true},
			templateFile{Path: "etc/conf.yaml", Text: servicetpl.MustRead("conf.yaml.tpl"), GoFmt: false},
			templateFile{Path: "internal/config/config.go", Text: servicetpl.MustRead("config.go.tpl"), GoFmt: true},
			templateFile{Path: "internal/svc/service_context.go", Text: servicetpl.MustRead("service_context.go.tpl"), GoFmt: true},
			templateFile{Path: "internal/server/grpc.go", Text: servicetpl.MustRead("grpc.go.tpl"), GoFmt: true},
		)
	default:
		return nil, fmt.Errorf("unsupported project kind %q", kind)
	}

	return files, nil
}

func resolveImportRoot(outputDir, moduleOverride string) (modulePath, importRoot string, createGoMod bool, err error) {
	if moduleOverride != "" {
		modulePath = moduleOverride
		importRoot = moduleOverride
		createGoMod = true
		return
	}

	modulePath, moduleDir, err := findModule(outputDir)
	if err != nil {
		return "", "", false, errors.New("output dir must be inside a Go module or use --module")
	}

	relOutput, err := filepath.Rel(moduleDir, outputDir)
	if err != nil {
		return "", "", false, err
	}
	if relOutput == "." {
		importRoot = modulePath
		return modulePath, importRoot, false, nil
	}

	importRoot = modulePath + "/" + filepath.ToSlash(relOutput)
	return modulePath, importRoot, false, nil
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
			return "", "", errors.New("go.mod not found")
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
		if modulePath != "" {
			return modulePath, nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("module path not found in %s", goMod)
}

const goModTemplate = `module {{ .ModulePath }}

go 1.25.0
`
