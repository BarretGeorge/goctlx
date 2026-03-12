package command

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	servicegen "goctlx/internal/generator/service"
)

var executeService = runStandaloneService

type serviceOptions struct {
	PB       string
	Dir      string
	Template string
	Suffix   string
	DryRun   bool
}

func runService(args []string, stdout, stderr io.Writer) int {
	if isHelpRequest(args) {
		printServiceUsage(stdout)
		return 0
	}

	opts, err := parseServiceOptions(args)
	if err != nil {
		fmt.Fprintf(stderr, "parse service options: %v\n\n", err)
		printServiceUsage(stderr)
		return 2
	}
	if err := opts.Validate(); err != nil {
		fmt.Fprintf(stderr, "invalid service options: %v\n\n", err)
		printServiceUsage(stderr)
		return 2
	}

	if err := executeService(opts, stdout); err != nil {
		fmt.Fprintf(stderr, "generate service: %v\n", err)
		return 1
	}

	return 0
}

func parseServiceOptions(args []string) (serviceOptions, error) {
	var opts serviceOptions

	fs := flag.NewFlagSet("service", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	fs.StringVar(&opts.PB, "pb", "", "path to the .proto file")
	fs.StringVar(&opts.Dir, "dir", "", "target dir")
	fs.StringVar(&opts.Dir, "d", "", "target dir")
	fs.StringVar(&opts.Template, "template", "", "template path override")
	fs.StringVar(&opts.Suffix, "suffix", "", "output file suffix override")
	fs.BoolVar(&opts.DryRun, "dry_run", false, "print generation actions without executing them")

	if err := fs.Parse(args); err != nil {
		return opts, err
	}
	if fs.NArg() > 0 {
		return opts, fmt.Errorf("unexpected arguments: %s", strings.Join(fs.Args(), " "))
	}

	return opts, nil
}

func (o serviceOptions) Validate() error {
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

func runStandaloneService(opts serviceOptions, stdout io.Writer) error {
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
		fmt.Fprintf(stdout, "render service scaffolds for %s -> %s\n", pbPath, outputDir)
	}

	return servicegen.Generate(servicegen.Options{
		ProtoPath:    pbPath,
		OutputDir:    outputDir,
		TemplatePath: templatePath,
		Suffix:       strings.TrimSpace(opts.Suffix),
		DryRun:       opts.DryRun,
	})
}

func printServiceUsage(w io.Writer) {
	fmt.Fprint(w, `Generate service logic and gRPC service files from protobuf

Usage:
  goctlx service [flags]

Examples:
  goctlx service -dir="./service" -pb="./protoc/demo.proto"
  goctlx service -dir="./service" -pb="./protoc/demo.proto" --template="./templates/service.go.tmpl"

Common flags:
      --pb string         Path to the .proto file
  -d, --dir string        The target dir
      --template string   Template file override, or a directory containing logic.go.tpl and grpc_service.go.tpl
      --suffix string     Output file suffix override
      --dry_run           Print generation actions without executing them
`)
}
