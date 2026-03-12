package command

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunNewHelpDoesNotInvokeGenerator(t *testing.T) {
	previousExecute := executeNewProject
	t.Cleanup(func() {
		executeNewProject = previousExecute
	})

	executeNewProject = func(opts newProjectOptions, stdout io.Writer) error {
		t.Fatal("executeNewProject should not be called for help")
		return nil
	}

	stdout := &strings.Builder{}
	stderr := &strings.Builder{}
	code := Run([]string{"new", "--help"}, stdout, stderr)
	if code != 0 {
		t.Fatalf("Run() exit code = %d, want 0", code)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	if !strings.Contains(stdout.String(), "Create new project scaffolds") {
		t.Fatalf("stdout = %q, want new help", stdout.String())
	}
}

func TestRunNewAPIRequiresDir(t *testing.T) {
	stdout := &strings.Builder{}
	stderr := &strings.Builder{}
	code := Run([]string{"new", "api"}, stdout, stderr)
	if code != 2 {
		t.Fatalf("Run() exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "missing -dir") {
		t.Fatalf("stderr = %q, want missing -dir", stderr.String())
	}
}

func TestRunNewAPIGeneratesProject(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("Abs(repoRoot) error = %v", err)
	}

	dir, err := os.MkdirTemp(repoRoot, "new-api-*")
	if err != nil {
		t.Fatalf("MkdirTemp() error = %v", err)
	}
	t.Cleanup(func() {
		_ = os.RemoveAll(dir)
	})

	outDir := filepath.Join(dir, "demoapi")

	stdout := &strings.Builder{}
	stderr := &strings.Builder{}
	code := Run([]string{
		"new", "api",
		"-dir=" + outDir,
		"--module=example.com/demoapi",
		"--app=demoapi",
	}, stdout, stderr)
	if code != 0 {
		t.Fatalf("Run() exit code = %d, want 0; stderr=%q", code, stderr.String())
	}

	checks := []struct {
		path     string
		contains []string
	}{
		{
			path: filepath.Join(outDir, "go.mod"),
			contains: []string{
				"module example.com/demoapi",
			},
		},
		{
			path: filepath.Join(outDir, "main.go"),
			contains: []string{
				`"example.com/demoapi/internal/config"`,
				`"example.com/demoapi/internal/router"`,
				`"example.com/demoapi/internal/svc"`,
			},
		},
		{
			path: filepath.Join(outDir, "etc", "conf.yaml"),
			contains: []string{
				"Name: demoapi",
			},
		},
		{
			path: filepath.Join(outDir, "internal", "router", "router_gen.go"),
			contains: []string{
				"func RegisterHandlers(server *rest.Server, serverCtx *svc.ServiceContext)",
			},
		},
	}

	for _, check := range checks {
		data, err := os.ReadFile(check.path)
		if err != nil {
			t.Fatalf("ReadFile(%s) error = %v", check.path, err)
		}
		text := string(data)
		for _, want := range check.contains {
			if !strings.Contains(text, want) {
				t.Fatalf("generated file %s missing %q\n%s", check.path, want, text)
			}
		}
	}
}

func TestRunNewServiceGeneratesProject(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("Abs(repoRoot) error = %v", err)
	}

	dir, err := os.MkdirTemp(repoRoot, "new-service-*")
	if err != nil {
		t.Fatalf("MkdirTemp() error = %v", err)
	}
	t.Cleanup(func() {
		_ = os.RemoveAll(dir)
	})

	outDir := filepath.Join(dir, "demoservice")

	stdout := &strings.Builder{}
	stderr := &strings.Builder{}
	code := Run([]string{
		"new", "service",
		"-dir=" + outDir,
		"--module=example.com/demoservice",
		"--app=demoservice",
	}, stdout, stderr)
	if code != 0 {
		t.Fatalf("Run() exit code = %d, want 0; stderr=%q", code, stderr.String())
	}

	checks := []struct {
		path     string
		contains []string
	}{
		{
			path: filepath.Join(outDir, "go.mod"),
			contains: []string{
				"module example.com/demoservice",
			},
		},
		{
			path: filepath.Join(outDir, "main.go"),
			contains: []string{
				`"example.com/demoservice/internal/config"`,
				`"example.com/demoservice/internal/server"`,
				`"example.com/demoservice/internal/svc"`,
			},
		},
		{
			path: filepath.Join(outDir, "etc", "conf.yaml"),
			contains: []string{
				"Name: demoservice",
			},
		},
		{
			path: filepath.Join(outDir, "internal", "server", "grpc.go"),
			contains: []string{
				"func NewGrpcServer(conf config.GrpcConfig, svcCtx *svc.ServiceContext) *GrpcServer",
				"// TODO: register service ...",
			},
		},
	}

	for _, check := range checks {
		data, err := os.ReadFile(check.path)
		if err != nil {
			t.Fatalf("ReadFile(%s) error = %v", check.path, err)
		}
		text := string(data)
		for _, want := range check.contains {
			if !strings.Contains(text, want) {
				t.Fatalf("generated file %s missing %q\n%s", check.path, want, text)
			}
		}
	}
}
