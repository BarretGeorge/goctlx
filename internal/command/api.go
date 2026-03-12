package command

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	apigen "goctlx/internal/generator/api"
)

var executeAPI = runStandaloneAPI

type apiOptions struct {
	PB       string
	Dir      string
	Template string
	DryRun   bool
}

func runAPI(args []string, stdout, stderr io.Writer) int {
	if isHelpRequest(args) {
		printAPIUsage(stdout)
		return 0
	}

	opts, err := parseAPIOptions(args)
	if err != nil {
		fmt.Fprintf(stderr, "parse api options: %v\n\n", err)
		printAPIUsage(stderr)
		return 2
	}
	if err := opts.Validate(); err != nil {
		fmt.Fprintf(stderr, "invalid api options: %v\n\n", err)
		printAPIUsage(stderr)
		return 2
	}

	if err := executeAPI(opts, stdout); err != nil {
		fmt.Fprintf(stderr, "generate api: %v\n", err)
		return 1
	}

	return 0
}

func parseAPIOptions(args []string) (apiOptions, error) {
	var opts apiOptions

	fs := flag.NewFlagSet("api", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	fs.StringVar(&opts.PB, "pb", "", "path to the .proto file")
	fs.StringVar(&opts.Dir, "dir", "", "target dir")
	fs.StringVar(&opts.Dir, "d", "", "target dir")
	fs.StringVar(&opts.Template, "template", "", "template directory override")
	fs.BoolVar(&opts.DryRun, "dry_run", false, "print generation actions without executing them")

	if err := fs.Parse(args); err != nil {
		return opts, err
	}
	if fs.NArg() > 0 {
		return opts, fmt.Errorf("unexpected arguments: %s", strings.Join(fs.Args(), " "))
	}

	return opts, nil
}

func (o apiOptions) Validate() error {
	if strings.TrimSpace(o.PB) == "" {
		return errors.New("missing -pb")
	}
	if filepath.Ext(strings.TrimSpace(o.PB)) != ".proto" {
		return fmt.Errorf("unsupported proto file %q", o.PB)
	}
	if strings.TrimSpace(o.Dir) == "" {
		return errors.New("missing -dir")
	}

	return nil
}

func runStandaloneAPI(opts apiOptions, stdout io.Writer) error {
	pbPath, err := filepath.Abs(strings.TrimSpace(opts.PB))
	if err != nil {
		return err
	}
	outputDir, err := filepath.Abs(strings.TrimSpace(opts.Dir))
	if err != nil {
		return err
	}
	templatePath := strings.TrimSpace(opts.Template)
	if templatePath != "" {
		templatePath, err = filepath.Abs(templatePath)
		if err != nil {
			return err
		}
	}

	if opts.DryRun {
		fmt.Fprintf(stdout, "render api scaffolds for %s -> %s\n", pbPath, outputDir)
	}

	return apigen.Generate(apigen.Options{
		ProtoPath:    pbPath,
		OutputDir:    outputDir,
		TemplatePath: templatePath,
		DryRun:       opts.DryRun,
	})
}

func printAPIUsage(w io.Writer) {
	fmt.Fprint(w, `Generate API logic, handlers, and routes from protobuf

Usage:
  goctlx api [flags]

Examples:
  goctlx api -dir="./gen/api" -pb="./protoc/demo.proto"
  goctlx api -dir="./gen/api" -pb="./protoc/demo.proto" --template="./templates/api"

Common flags:
      --pb string         Path to the .proto file
  -d, --dir string        The target dir
      --template string   Template directory override containing handler.go.tpl, logic.go.tpl, routes.go.tpl, router.go.tpl, service_context.go.tpl
      --dry_run           Print generation actions without executing them
`)
}
