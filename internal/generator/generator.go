package generator

import (
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
)

func Execute(opts Options, stdout io.Writer) error {
	if err := opts.Validate(); err != nil {
		return err
	}

	if !opts.DryRun && !opts.TemplateOnly {
		if err := ensureDependencies(opts); err != nil {
			return err
		}
	}

	if err := renderTemplateTargets(opts, stdout); err != nil {
		return err
	}
	if opts.TemplateOnly {
		return nil
	}

	args := buildProtocArgs(opts)
	if len(args) == 0 {
		return nil
	}
	if opts.DryRun {
		fmt.Fprintf(stdout, "protoc %s\n", shellJoin(args))
		return nil
	}

	cmd := exec.Command("protoc", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		if len(output) == 0 {
			return fmt.Errorf("protoc failed: %w", err)
		}
		return fmt.Errorf("protoc failed: %w\n%s", err, strings.TrimSpace(string(output)))
	}

	fmt.Fprintf(stdout, "generated protoc targets [%s] for %d proto file(s)\n", joinTargetKinds(selectedProtocTargets(opts)), len(opts.Protos))
	return nil
}

func ensureDependencies(opts Options) error {
	selected := selectedProtocTargets(opts)
	if len(selected) == 0 {
		return nil
	}

	required := []dependency{
		{
			tool: "protoc",
			hint: "install Protocol Buffers compiler and ensure `protoc` is in PATH",
		},
	}
	if hasTarget(opts, TargetPB) {
		required = append(required,
			dependency{
				tool: "protoc-gen-go",
				hint: "go install google.golang.org/protobuf/cmd/protoc-gen-go@latest",
			},
			dependency{
				tool: "protoc-gen-go-grpc",
				hint: "go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest",
			},
		)
	}
	if hasTarget(opts, TargetGateway) {
		required = append(required, dependency{
			tool: "protoc-gen-grpc-gateway",
			hint: "go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest",
		})
	}

	for _, dep := range required {
		if _, err := exec.LookPath(dep.tool); err != nil {
			return fmt.Errorf("missing required tool %q: %s", dep.tool, dep.hint)
		}
	}

	return nil
}

type dependency struct {
	tool string
	hint string
}

func buildProtocArgs(opts Options) []string {
	if len(selectedProtocTargets(opts)) == 0 {
		return nil
	}

	args := make([]string, 0, len(opts.ProtoPaths)+len(opts.Protos)+12)
	for _, includePath := range buildIncludePaths(opts) {
		args = append(args, "-I", includePath)
	}

	if hasTarget(opts, TargetPB) {
		pbOut := resolveOutputDir(opts, TargetPB)
		args = append(args,
			fmt.Sprintf("--go_out=%s", pbOut),
			fmt.Sprintf("--go_opt=paths=%s", opts.Paths),
			fmt.Sprintf("--go-grpc_out=%s", pbOut),
			fmt.Sprintf("--go-grpc_opt=paths=%s", opts.Paths),
			fmt.Sprintf("--go-grpc_opt=require_unimplemented_servers=%t", opts.RequireUnimplementedServers),
		)
	}

	if hasTarget(opts, TargetGateway) {
		gatewayOut := resolveOutputDir(opts, TargetGateway)
		gatewayOpts := []string{fmt.Sprintf("paths=%s", opts.Paths)}
		if opts.GenerateUnboundMethods {
			gatewayOpts = append(gatewayOpts, "generate_unbound_methods=true")
		}
		if effectiveStandaloneGateway(opts) {
			gatewayOpts = append(gatewayOpts, "standalone=true")
		}

		args = append(args,
			fmt.Sprintf("--grpc-gateway_out=%s", gatewayOut),
			fmt.Sprintf("--grpc-gateway_opt=%s", strings.Join(gatewayOpts, ",")),
		)
	}

	args = append(args, opts.Protos...)
	return args
}

func effectiveStandaloneGateway(opts Options) bool {
	if opts.StandaloneGateway {
		return true
	}
	if !hasTarget(opts, TargetGateway) {
		return false
	}
	if !hasTarget(opts, TargetPB) {
		return true
	}
	return resolveOutputDir(opts, TargetGateway) != resolveOutputDir(opts, TargetPB)
}

func buildIncludePaths(opts Options) []string {
	seen := map[string]struct{}{}
	paths := make([]string, 0, len(opts.ProtoPaths)+len(opts.Protos)+1)

	appendPath := func(path string) {
		path = filepath.Clean(path)
		if path == "" {
			return
		}
		if _, ok := seen[path]; ok {
			return
		}
		seen[path] = struct{}{}
		paths = append(paths, path)
	}

	appendPath(".")
	for _, includePath := range opts.ProtoPaths {
		appendPath(includePath)
	}
	for _, proto := range opts.Protos {
		appendPath(filepath.Dir(proto))
	}

	return paths
}

func shellJoin(parts []string) string {
	quoted := make([]string, 0, len(parts))
	for _, part := range parts {
		if part == "" {
			quoted = append(quoted, "''")
			continue
		}

		if strings.ContainsAny(part, " \t\n'\"\\") {
			quoted = append(quoted, "'"+strings.ReplaceAll(part, "'", "'\"'\"'")+"'")
			continue
		}

		quoted = append(quoted, part)
	}

	return strings.Join(quoted, " ")
}

func requireProtoImportPath(proto ProtoData, target TargetKind) error {
	if strings.TrimSpace(proto.GoPackageImportPath) == "" {
		return fmt.Errorf("target %q requires option go_package with an import path in %q", target, proto.Path)
	}
	return nil
}
