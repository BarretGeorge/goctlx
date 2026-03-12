package command

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunAPIHelpDoesNotInvokeGenerator(t *testing.T) {
	previousExecute := executeAPI
	t.Cleanup(func() {
		executeAPI = previousExecute
	})

	executeAPI = func(opts apiOptions, stdout io.Writer) error {
		t.Fatal("executeAPI should not be called for help")
		return nil
	}

	stdout := &strings.Builder{}
	stderr := &strings.Builder{}
	code := Run([]string{"api", "--help"}, stdout, stderr)
	if code != 0 {
		t.Fatalf("Run() exit code = %d, want 0", code)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	if !strings.Contains(stdout.String(), "Generate API logic, handlers, and routes from protobuf") {
		t.Fatalf("stdout = %q, want api help", stdout.String())
	}
}

func TestRunAPIRequiresPBAndDir(t *testing.T) {
	tests := []struct {
		args []string
		want string
	}{
		{args: []string{"api", "-dir=./gen/api"}, want: "missing -pb"},
		{args: []string{"api", "-pb=demo.proto"}, want: "missing -dir"},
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

func TestRunAPIGeneratesScaffolds(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("Abs(repoRoot) error = %v", err)
	}

	dir, err := os.MkdirTemp(repoRoot, "api-command-*")
	if err != nil {
		t.Fatalf("MkdirTemp() error = %v", err)
	}
	t.Cleanup(func() {
		_ = os.RemoveAll(dir)
	})

	outDir := filepath.Join(dir, "gen", "api")
	protoPath := filepath.Join(dir, "demo.proto")

	content := `syntax = "proto3";

package apis.demo.v1;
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

  // 查询会员信息
  rpc GetMemberInfo(GetMemberInfoReq) returns (GetMemberInfoResp) {
    option (google.api.http) = {
      get: "/v1/demo/getMemberInfo/{member_id}"
    };
  }
}

message SayHelloReq {
  string name = 1;
}

message SayHelloResp {
  string message = 1;
}

message GetMemberInfoReq {
  string member_id = 1;
}

message GetMemberInfoResp {
  string member_info = 1;
}`
	if err := os.WriteFile(protoPath, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(proto) error = %v", err)
	}

	stdout := &strings.Builder{}
	stderr := &strings.Builder{}
	code := Run([]string{"api", "-dir=" + outDir, "-pb=" + protoPath}, stdout, stderr)
	if code != 0 {
		t.Fatalf("Run() exit code = %d, want 0; stderr=%q", code, stderr.String())
	}

	checks := []struct {
		path     string
		contains []string
	}{
		{
			path: filepath.Join(outDir, "internal", "svc", "service_context.go"),
			contains: []string{
				"type ServiceContext struct{}",
			},
		},
		{
			path: filepath.Join(outDir, "internal", "logic", "demov1", "demo_logic.go"),
			contains: []string{
				"type DemoLogic struct",
				"func (l *DemoLogic) SayHello(",
				"// GetMemberInfo 查询会员信息",
				`pb "github.com/example/project/generated/pb/demo/v1"`,
			},
		},
		{
			path: filepath.Join(outDir, "internal", "handler", "demov1", "say_hello_handler.go"),
			contains: []string{
				"func SayHelloHandler(svcCtx *svc.ServiceContext) http.HandlerFunc",
				"logic := demov1.NewDemoLogic(svcCtx)",
			},
		},
		{
			path: filepath.Join(outDir, "internal", "handler", "demov1", "get_member_info_handler.go"),
			contains: []string{
				"func GetMemberInfoHandler(svcCtx *svc.ServiceContext) http.HandlerFunc",
				`req.MemberId = value`,
			},
		},
		{
			path: filepath.Join(outDir, "internal", "router", "demo", "v1", "demo_service_gen.go"),
			contains: []string{
				"func GetDemoServiceGenApis(svcCtx *svc.ServiceContext) []xhttp.API",
				`Service: "示例服务"`,
				`Desc:    "示例接口"`,
				`Method:  http.MethodPost`,
				`Path:    "/v1/demo/sayHello"`,
				"Handler: demov1.SayHelloHandler(svcCtx)",
				"func RegisterDemoServiceGenHandlers(server *rest.Server, svcCtx *svc.ServiceContext)",
				"server.AddRoutes(xhttp.GetRoutes(GetDemoServiceGenApis(svcCtx)))",
			},
		},
		{
			path: filepath.Join(outDir, "internal", "router", "router_gen.go"),
			contains: []string{
				"func RegisterHandlers(server *rest.Server, serverCtx *svc.ServiceContext)",
				"v1.RegisterDemoServiceGenHandlers(server, serverCtx)",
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
