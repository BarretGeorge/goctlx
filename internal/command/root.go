package command

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"goctlx/internal/generator"
)

type multiValueFlag []string

func (f *multiValueFlag) String() string {
	return strings.Join(*f, ",")
}

func (f *multiValueFlag) Set(value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return errors.New("value cannot be empty")
	}

	*f = append(*f, value)
	return nil
}

type keyValueFlag map[string]string

func (f *keyValueFlag) String() string {
	if *f == nil {
		return ""
	}

	parts := make([]string, 0, len(*f))
	for key, value := range *f {
		parts = append(parts, key+"="+value)
	}

	return strings.Join(parts, ",")
}

func (f *keyValueFlag) Set(value string) error {
	key, item, ok := strings.Cut(value, "=")
	if !ok {
		return fmt.Errorf("expected target=value, got %q", value)
	}

	key = strings.TrimSpace(key)
	item = strings.TrimSpace(item)
	if key == "" || item == "" {
		return fmt.Errorf("expected target=value, got %q", value)
	}

	if *f == nil {
		*f = map[string]string{}
	}
	(*f)[key] = item
	return nil
}

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printRootUsage(stdout)
		return 0
	}

	switch args[0] {
	case "help", "-h", "--help":
		printRootUsage(stdout)
		return 0
	case "code":
		return runCode(args[1:], stdout, stderr)
	case "generate", "gen":
		return runGenerate(args[1:], stdout, stderr)
	case "service":
		return runService(args[1:], stdout, stderr)
	case "api":
		return runAPI(args[1:], stdout, stderr)
	case "new":
		return runNew(args[1:], stdout, stderr)
	case "model":
		return runModel(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n", args[0])
		printRootUsage(stderr)
		return 2
	}
}

func runCode(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printCodeUsage(stdout)
		return 0
	}

	switch args[0] {
	case "help", "-h", "--help":
		printCodeUsage(stdout)
		return 0
	case "generate", "gen":
		return runGenerate(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown code subcommand %q\n\n", args[0])
		printCodeUsage(stderr)
		return 2
	}
}

func runGenerate(args []string, stdout, stderr io.Writer) int {
	opts, showHelp, err := parseGenerateOptions(args)
	if err != nil {
		fmt.Fprintf(stderr, "parse generate options: %v\n\n", err)
		printGenerateUsage(stderr)
		return 2
	}
	if showHelp {
		printGenerateUsage(stdout)
		return 0
	}

	if err := opts.Validate(); err != nil {
		fmt.Fprintf(stderr, "invalid generate options: %v\n", err)
		return 2
	}

	if err := generator.Execute(opts, stdout); err != nil {
		fmt.Fprintf(stderr, "generate code: %v\n", err)
		return 1
	}

	return 0
}

func parseGenerateOptions(args []string) (generator.Options, bool, error) {
	opts := generator.DefaultOptions()

	fs := flag.NewFlagSet("generate", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var (
		protos     multiValueFlag
		protoPaths multiValueFlag
		targets    multiValueFlag
		targetsCSV string
		templateKV keyValueFlag
		outKV      keyValueFlag
		suffixKV   keyValueFlag
	)

	fs.Var(&protos, "proto", "path to a .proto file, can be used multiple times")
	fs.Var(&protoPaths, "I", "additional proto include path, can be used multiple times")
	fs.Var(&protoPaths, "proto_path", "additional proto include path, can be used multiple times")
	fs.Var(&targets, "target", "target to generate, can be used multiple times")
	fs.StringVar(&targetsCSV, "targets", "", "comma-separated targets: pb,gateway,service,api,model")
	fs.StringVar(&opts.BusinessDir, "business_dir", opts.BusinessDir, "business project root used to resolve templates and default outputs")
	fs.StringVar(&opts.TemplateDir, "template_dir", opts.TemplateDir, "template directory under the business project root")
	fs.Var(&templateKV, "template", "template override in target=path form")
	fs.Var(&outKV, "out", "output override in target=dir form")
	fs.Var(&suffixKV, "suffix", "filename suffix override in target=suffix form")
	fs.StringVar(&opts.Paths, "paths", opts.Paths, "protoc path mode: source_relative or import")
	fs.BoolVar(&opts.RequireUnimplementedServers, "require_unimplemented_servers", false, "emit must-embed unimplemented server stubs in gRPC service code")
	fs.BoolVar(&opts.GenerateUnboundMethods, "generate_unbound_methods", false, "generate gateway handlers for methods without google.api.http annotations")
	fs.BoolVar(&opts.StandaloneGateway, "standalone_gateway", false, "force standalone grpc-gateway generation")
	fs.BoolVar(&opts.TemplateOnly, "template_only", false, "render template targets only and skip protoc targets")
	fs.BoolVar(&opts.DryRun, "dry_run", false, "print generation actions without executing them")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return opts, true, nil
		}

		return opts, false, err
	}

	opts.Protos = append(opts.Protos, protos...)
	opts.Protos = append(opts.Protos, fs.Args()...)
	opts.ProtoPaths = append(opts.ProtoPaths, protoPaths...)

	for i, proto := range opts.Protos {
		opts.Protos[i] = filepath.Clean(proto)
	}
	opts.BusinessDir = filepath.Clean(opts.BusinessDir)
	for i, proto := range opts.Protos {
		if !filepath.IsAbs(proto) {
			opts.Protos[i] = filepath.Clean(filepath.Join(opts.BusinessDir, proto))
		}
	}
	for i, protoPath := range opts.ProtoPaths {
		protoPath = filepath.Clean(protoPath)
		if !filepath.IsAbs(protoPath) {
			protoPath = filepath.Clean(filepath.Join(opts.BusinessDir, protoPath))
		}
		opts.ProtoPaths[i] = protoPath
	}
	if strings.TrimSpace(opts.TemplateDir) != "" {
		opts.TemplateDir = filepath.Clean(opts.TemplateDir)
	}

	parsedTargets, err := generator.ParseTargetKinds(append(targets, targetsCSV))
	if err != nil {
		return opts, false, err
	}
	if len(parsedTargets) == 0 {
		parsedTargets = generator.DefaultTargetKinds()
	}
	opts.Targets = parsedTargets

	if opts.TemplateOverrides, err = convertTargetMap(templateKV, true); err != nil {
		return opts, false, err
	}
	if opts.OutputOverrides, err = convertTargetMap(outKV, true); err != nil {
		return opts, false, err
	}
	if opts.SuffixOverrides, err = convertTargetMap(suffixKV, false); err != nil {
		return opts, false, err
	}

	return opts, false, nil
}

func convertTargetMap(raw map[string]string, cleanPath bool) (map[generator.TargetKind]string, error) {
	if len(raw) == 0 {
		return map[generator.TargetKind]string{}, nil
	}

	out := make(map[generator.TargetKind]string, len(raw))
	for key, value := range raw {
		target, err := generator.ParseTargetKind(key)
		if err != nil {
			return nil, err
		}
		if cleanPath {
			value = filepath.Clean(value)
		}
		out[target] = value
	}

	return out, nil
}

func printRootUsage(w io.Writer) {
	fmt.Fprintf(w, `goctlx generates Go code from protobuf definitions.

Default layout under business_dir:
  generated/pb        protoc Go and gRPC stubs
  generated/pb        grpc-gateway output
  internal/service    service layer scaffolds
  internal/api        API/controller scaffolds
  internal/model      database model scaffolds

Usage:
  goctlx gen --business_dir apps/demo --proto protoc/demo.proto --targets pb,gateway
  goctlx gen --business_dir apps/demo --proto protoc/demo.proto --targets service,api,model --template_only
  goctlx gen --business_dir apps/demo --proto protoc/demo.proto --targets service,api,model --template_dir templates/codegen --template_only
  goctlx gen --business_dir apps/demo --proto protoc/demo.proto --template service=templates/service.go.tmpl
  goctlx model mysql datasource -url="root:pass@tcp(127.0.0.1:3306)/demo" -dir="gen" -cache=true --style=go_zero
  goctlx model mongo -type=User -dir=model --style=go_zero
  goctlx service -dir="./service" -pb="./protoc/demo.proto"
  goctlx api -dir="./gen/api" -pb="./protoc/demo.proto"
  goctlx new service -dir="./apps/demo/service"
  goctlx new api -dir="./apps/demo/api"

Commands:
  code        Code generation commands
  generate    Alias of "code generate"
  gen         Alias of "code generate"
  service     Generate service scaffolds from protobuf
  api         Generate API scaffolds from protobuf
  new         Create new project scaffolds
  model       Model generation commands
`)
}

func printCodeUsage(w io.Writer) {
	fmt.Fprint(w, `Usage:
  goctlx code generate [flags] [proto files...]
  goctlx code gen [flags] [proto files...]

Subcommands:
  generate    Generate protobuf-derived code into structured directories
  gen         Alias of "generate"
`)
}

func printGenerateUsage(w io.Writer) {
	fmt.Fprintf(w, `Usage:
  goctlx gen --business_dir apps/demo --proto protoc/demo.proto --targets pb,gateway
  goctlx gen --business_dir apps/demo --proto protoc/demo.proto --targets service,api,model --template_only
  goctlx gen --business_dir apps/demo --proto protoc/demo.proto --targets service,api,model --template_dir templates/codegen --template_only
  goctlx gen --business_dir apps/demo --proto protoc/demo.proto --template service=templates/service.go.tmpl
  goctlx gen --business_dir apps/demo --proto protoc/demo.proto --out model=internal/domain/model

Targets:
  %s

Flags:
  --proto                         Path to a .proto file. Can be used multiple times.
  -I, --proto_path                Additional include path for protoc. Can be used multiple times.
  --target                        Generation target. Can be used multiple times.
  --targets                       Comma-separated generation targets. Default: %s.
  --business_dir                  Business project root used to resolve templates and default outputs. Default: .
  --template_dir                  Template directory under the business project root. Overrides project defaults for matching targets.
  --template                      Template override in target=path form, resolved under business_dir when relative. Highest priority.
  --out                           Output directory override in target=dir form, resolved under business_dir when relative.
  --suffix                        Filename suffix override in target=suffix form.
  --paths                         protoc path mode: source_relative or import. Default: source_relative.
  --require_unimplemented_servers Emit must-embed unimplemented server stubs in gRPC service code.
  --generate_unbound_methods      Generate gateway handlers for methods without HTTP annotations.
  --standalone_gateway            Force standalone grpc-gateway generation.
  --template_only                 Render template targets only and skip protoc targets.
  --dry_run                       Print generation actions without executing them.

Template priority:
  1. --template target=...
  2. --template_dir/<target>.go.tmpl under business_dir
  3. built-in templates bundled with goctlx
`, generator.ValidTargetKindsCSV(), generator.DefaultTargetKindsCSV())
}
