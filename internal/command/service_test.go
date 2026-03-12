package command

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunServiceHelpDoesNotInvokeGenerator(t *testing.T) {
	previousExecute := executeService
	t.Cleanup(func() {
		executeService = previousExecute
	})

	executeService = func(opts serviceOptions, stdout io.Writer) error {
		t.Fatal("executeService should not be called for help")
		return nil
	}

	stdout := &strings.Builder{}
	stderr := &strings.Builder{}
	code := Run([]string{"service", "--help"}, stdout, stderr)
	if code != 0 {
		t.Fatalf("Run() exit code = %d, want 0", code)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	if !strings.Contains(stdout.String(), "Generate service logic and gRPC service files from protobuf") {
		t.Fatalf("stdout = %q, want service help", stdout.String())
	}
}

func TestRunServiceRequiresPBAndDir(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{args: []string{"service", "-dir=./service"}, want: "missing -pb"},
		{args: []string{"service", "-pb=demo.proto"}, want: "missing -dir"},
	}

	for _, tt := range tests {
		stdout := &strings.Builder{}
		stderr := &strings.Builder{}
		code := Run(tt.args, stdout, stderr)
		if code != 2 {
			t.Fatalf("Run(%v) exit code = %d, want 2", tt.args, code)
		}
		if !strings.Contains(stderr.String(), tt.want) {
			t.Fatalf("stderr = %q, want %q", stderr.String(), tt.want)
		}
	}
}

func TestRunServiceGeneratesServiceFiles(t *testing.T) {
	dir := t.TempDir()
	outDir := filepath.Join(dir, "service")
	protoPath := filepath.Join(dir, "demo.proto")

	content := `syntax = "proto3";

package demo.v1;
option go_package = "github.com/example/project/generated/pb/demo/v1;demov1";

// 示例服务
service DemoService {
  // 示例接口
  rpc SayHello(SayHelloReq) returns (SayHelloResp) {
    option (google.api.http) = {
      post: "/v1/demo/sayHello"
      body: "*"
    };
  }
}

message SayHelloReq {
  string name = 1;
}

message SayHelloResp {
  string message = 1;
}`
	if err := os.WriteFile(protoPath, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(proto) error = %v", err)
	}

	stdout := &strings.Builder{}
	stderr := &strings.Builder{}
	code := Run([]string{"service", "-dir=" + outDir, "-pb=" + protoPath}, stdout, stderr)
	if code != 0 {
		t.Fatalf("Run() exit code = %d, want 0; stderr=%q", code, stderr.String())
	}

	rendered := filepath.Join(outDir, "say_hello_logic.go")
	data, err := os.ReadFile(rendered)
	if err != nil {
		t.Fatalf("ReadFile(%s) error = %v", rendered, err)
	}

	text := string(data)
	if !strings.Contains(text, "type SayHelloLogic struct") {
		t.Fatalf("generated service file missing logic type:\n%s", text)
	}
	if !strings.Contains(text, "func (s *SayHelloLogic) SayHello(") {
		t.Fatalf("generated service file missing rpc method:\n%s", text)
	}
	if !strings.Contains(text, `demov1 "github.com/example/project/generated/pb/demo/v1"`) {
		t.Fatalf("generated service file missing proto import:\n%s", text)
	}
	if !strings.Contains(text, "// SayHelloLogic 示例接口") {
		t.Fatalf("generated service file missing logic comment:\n%s", text)
	}
	if !strings.Contains(text, "// NewSayHelloLogic 示例接口") {
		t.Fatalf("generated service file missing constructor comment:\n%s", text)
	}
	if !strings.Contains(text, "// SayHello 示例接口") {
		t.Fatalf("generated service file missing method comment:\n%s", text)
	}

	serviceRendered := filepath.Join(outDir, "demo_service.go")
	serviceData, err := os.ReadFile(serviceRendered)
	if err != nil {
		t.Fatalf("ReadFile(%s) error = %v", serviceRendered, err)
	}

	serviceText := string(serviceData)
	if !strings.Contains(serviceText, "type DemoService struct") {
		t.Fatalf("generated grpc service file missing service type:\n%s", serviceText)
	}
	if !strings.Contains(serviceText, "demov1.UnimplementedDemoServiceServer") {
		t.Fatalf("generated grpc service file missing unimplemented server embed:\n%s", serviceText)
	}
	if !strings.Contains(serviceText, "func NewDemoService(svcCtx *svc.ServiceContext) *DemoService") {
		t.Fatalf("generated grpc service file missing constructor:\n%s", serviceText)
	}
	if !strings.Contains(serviceText, "logic := NewSayHelloLogic(ctx, s.svcCtx)") {
		t.Fatalf("generated grpc service file missing logic call:\n%s", serviceText)
	}
	if !strings.Contains(serviceText, "return logic.SayHello(ctx, in)") {
		t.Fatalf("generated grpc service file missing rpc forwarding:\n%s", serviceText)
	}
	if !strings.Contains(serviceText, "// SayHello 示例接口") {
		t.Fatalf("generated grpc service file missing rpc comment:\n%s", serviceText)
	}
}
