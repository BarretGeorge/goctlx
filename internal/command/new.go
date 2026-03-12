package command

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	projectgen "goctlx/internal/generator/project"
)

var executeNewProject = runNewProject

type newProjectOptions struct {
	Kind   projectgen.Kind
	Dir    string
	Module string
	App    string
	DryRun bool
}

func runNew(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || isHelpRequest(args) {
		printNewUsage(stdout)
		return 0
	}

	switch args[0] {
	case "api":
		return runNewAPI(args[1:], stdout, stderr)
	case "service":
		return runNewService(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown new subcommand %q\n\n", args[0])
		printNewUsage(stderr)
		return 2
	}
}

func runNewAPI(args []string, stdout, stderr io.Writer) int {
	return runNewKind(projectgen.KindAPI, "api", args, stdout, stderr)
}

func runNewService(args []string, stdout, stderr io.Writer) int {
	return runNewKind(projectgen.KindService, "service", args, stdout, stderr)
}

func runNewKind(kind projectgen.Kind, label string, args []string, stdout, stderr io.Writer) int {
	if isHelpRequest(args) {
		printNewKindUsage(stdout, label)
		return 0
	}

	opts, err := parseNewProjectOptions(kind, args)
	if err != nil {
		fmt.Fprintf(stderr, "parse new %s options: %v\n\n", label, err)
		printNewKindUsage(stderr, label)
		return 2
	}
	if err := opts.Validate(); err != nil {
		fmt.Fprintf(stderr, "invalid new %s options: %v\n\n", label, err)
		printNewKindUsage(stderr, label)
		return 2
	}

	if err := executeNewProject(opts, stdout); err != nil {
		fmt.Fprintf(stderr, "create new %s project: %v\n", label, err)
		return 1
	}

	return 0
}

func parseNewProjectOptions(kind projectgen.Kind, args []string) (newProjectOptions, error) {
	opts := newProjectOptions{Kind: kind}

	fs := flag.NewFlagSet("new-"+string(kind), flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	fs.StringVar(&opts.Dir, "dir", "", "target dir")
	fs.StringVar(&opts.Dir, "d", "", "target dir")
	fs.StringVar(&opts.Module, "module", "", "go module path override for a standalone project")
	fs.StringVar(&opts.App, "app", "", "application name override")
	fs.BoolVar(&opts.DryRun, "dry_run", false, "print generation actions without executing them")

	if err := fs.Parse(args); err != nil {
		return opts, err
	}
	if fs.NArg() > 0 {
		return opts, fmt.Errorf("unexpected arguments: %s", strings.Join(fs.Args(), " "))
	}

	return opts, nil
}

func (o newProjectOptions) Validate() error {
	if strings.TrimSpace(o.Dir) == "" {
		return errors.New("missing -dir")
	}
	return nil
}

func runNewProject(opts newProjectOptions, stdout io.Writer) error {
	outputDir, err := filepath.Abs(strings.TrimSpace(opts.Dir))
	if err != nil {
		return err
	}

	if opts.DryRun {
		fmt.Fprintf(stdout, "create new %s project in %s\n", opts.Kind, outputDir)
	}

	return projectgen.Generate(projectgen.Options{
		Kind:      opts.Kind,
		OutputDir: outputDir,
		Module:    strings.TrimSpace(opts.Module),
		App:       strings.TrimSpace(opts.App),
		DryRun:    opts.DryRun,
	})
}

func printNewUsage(w io.Writer) {
	fmt.Fprint(w, `Create new project scaffolds

Usage:
  goctlx new <api|service> [flags]

Examples:
  goctlx new api -dir="./apps/demo/api"
  goctlx new api -dir="./apps/demo/api" --module="github.com/example/demoapi"
  goctlx new service -dir="./apps/demo/service"
  goctlx new service -dir="./apps/demo/service" --module="github.com/example/demoservice"
`)
}

func printNewKindUsage(w io.Writer, kind string) {
	fmt.Fprintf(w, `Create a new %s project scaffold

Usage:
  goctlx new %s [flags]

Common flags:
  -d, --dir string       The target dir
      --module string    Go module path override for a standalone project
      --app string       Application name override
      --dry_run          Print generation actions without executing them
`, kind, kind)
}
