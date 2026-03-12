package generator

import (
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseTargetKinds(t *testing.T) {
	got, err := ParseTargetKinds([]string{"service,api", "model", "all"})
	if err != nil {
		t.Fatalf("ParseTargetKinds() error = %v", err)
	}

	want := []TargetKind{TargetService, TargetAPI, TargetModel, TargetPB, TargetGateway}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseTargetKinds() = %#v, want %#v", got, want)
	}
}

func TestOptionsValidate(t *testing.T) {
	tests := []struct {
		name    string
		opts    Options
		wantErr bool
	}{
		{
			name: "valid built-in template fallback",
			opts: Options{
				Protos:            []string{"protoc/demo.proto"},
				Targets:           []TargetKind{TargetService},
				BusinessDir:       ".",
				TemplateOverrides: map[TargetKind]string{},
				OutputOverrides:   map[TargetKind]string{},
				SuffixOverrides:   map[TargetKind]string{},
				Paths:             "source_relative",
			},
		},
		{
			name: "template only without template target",
			opts: Options{
				Protos:            []string{"protoc/demo.proto"},
				Targets:           []TargetKind{TargetPB},
				BusinessDir:       ".",
				TemplateOverrides: map[TargetKind]string{},
				OutputOverrides:   map[TargetKind]string{},
				SuffixOverrides:   map[TargetKind]string{},
				Paths:             "source_relative",
				TemplateOnly:      true,
			},
			wantErr: true,
		},
		{
			name: "invalid proto suffix",
			opts: Options{
				Protos:            []string{"protoc/demo.txt"},
				Targets:           []TargetKind{TargetService},
				BusinessDir:       ".",
				TemplateOverrides: map[TargetKind]string{TargetService: "biz/templates/service.go.tmpl"},
				OutputOverrides:   map[TargetKind]string{},
				SuffixOverrides:   map[TargetKind]string{},
				Paths:             "source_relative",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.opts.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestBuildProtocArgs(t *testing.T) {
	opts := DefaultOptions()
	opts.Protos = []string{"api/greeter.proto"}
	opts.BusinessDir = "."
	opts.ProtoPaths = []string{"third_party/googleapis"}
	opts.Targets = []TargetKind{TargetPB, TargetGateway}
	opts.OutputOverrides = map[TargetKind]string{
		TargetPB:      "generated/pb",
		TargetGateway: "generated/gateway",
	}
	opts.GenerateUnboundMethods = true

	got := buildProtocArgs(opts)
	want := []string{
		"-I", ".",
		"-I", "third_party/googleapis",
		"-I", "api",
		"--go_out=generated/pb",
		"--go_opt=paths=source_relative",
		"--go-grpc_out=generated/pb",
		"--go-grpc_opt=paths=source_relative",
		"--go-grpc_opt=require_unimplemented_servers=false",
		"--grpc-gateway_out=generated/gateway",
		"--grpc-gateway_opt=paths=source_relative,generate_unbound_methods=true,standalone=true",
		"api/greeter.proto",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("buildProtocArgs() = %#v, want %#v", got, want)
	}
}

func TestParseProtoData(t *testing.T) {
	dir := t.TempDir()
	protoPath := filepath.Join(dir, "api", "user.proto")
	if err := os.MkdirAll(filepath.Dir(protoPath), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	content := `syntax = "proto3";

package user.v1;
option go_package = "github.com/example/project/gen/user/v1;userv1";

service UserService {
  rpc GetUser(GetUserRequest) returns (GetUserResponse) {
    option (google.api.http) = {
      get: "/v1/users/{id}"
    };
  }
}

message GetUserRequest {
  string id = 1;
}

message GetUserResponse {
  string name = 1;
  google.protobuf.Timestamp created_at = 2;
}`
	if err := os.WriteFile(protoPath, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	got, err := ParseProtoData(protoPath)
	if err != nil {
		t.Fatalf("ParseProtoData() error = %v", err)
	}

	if got.GoPackageName != "userv1" {
		t.Fatalf("GoPackageName = %q, want userv1", got.GoPackageName)
	}
	if got.Services[0].Methods[0].HTTPPath != "/v1/users/{id}" {
		t.Fatalf("HTTPPath = %q, want /v1/users/{id}", got.Services[0].Methods[0].HTTPPath)
	}
	if len(got.Messages) != 2 {
		t.Fatalf("len(Messages) = %d, want 2", len(got.Messages))
	}
	if got.Messages[1].Fields[1].GoType != "time.Time" {
		t.Fatalf("GoType = %q, want time.Time", got.Messages[1].Fields[1].GoType)
	}
	if !got.HasTimeField {
		t.Fatalf("HasTimeField = false, want true")
	}
}

func TestParseProtoDataCapturesServiceAndMethodComments(t *testing.T) {
	dir := t.TempDir()
	protoPath := filepath.Join(dir, "api", "demo.proto")
	if err := os.MkdirAll(filepath.Dir(protoPath), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	content := `syntax = "proto3";

package demo.v1;
option go_package = "github.com/example/project/generated/pb/demo/v1;demov1";

// 示例服务
service DemoService {
  // 示例接口
  rpc SayHello(SayHelloReq) returns (SayHelloResp);
}

message SayHelloReq {
  string name = 1;
}

message SayHelloResp {
  string message = 1;
}`
	if err := os.WriteFile(protoPath, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	got, err := ParseProtoData(protoPath)
	if err != nil {
		t.Fatalf("ParseProtoData() error = %v", err)
	}
	if len(got.Services) != 1 {
		t.Fatalf("len(Services) = %d, want 1", len(got.Services))
	}
	if got.Services[0].Comment != "示例服务" {
		t.Fatalf("service comment = %q, want 示例服务", got.Services[0].Comment)
	}
	if len(got.Services[0].Methods) != 1 {
		t.Fatalf("len(Methods) = %d, want 1", len(got.Services[0].Methods))
	}
	if got.Services[0].Methods[0].Comment != "示例接口" {
		t.Fatalf("method comment = %q, want 示例接口", got.Services[0].Methods[0].Comment)
	}
}

func TestExecuteTemplateTargets(t *testing.T) {
	dir := t.TempDir()
	protoPath := filepath.Join(dir, "protoc", "demo.proto")
	templateDir := filepath.Join(dir, "templates")

	if err := os.MkdirAll(filepath.Dir(protoPath), 0o755); err != nil {
		t.Fatalf("MkdirAll(proto) error = %v", err)
	}
	if err := os.MkdirAll(templateDir, 0o755); err != nil {
		t.Fatalf("MkdirAll(templateDir) error = %v", err)
	}

	protoContent := `syntax = "proto3";

package demo.v1;
option go_package = "github.com/example/project/generated/pb/demo/v1;demov1";

service DemoService {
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
	if err := os.WriteFile(protoPath, []byte(protoContent), 0o644); err != nil {
		t.Fatalf("WriteFile(proto) error = %v", err)
	}

	templates := map[string]string{
		"service.go.tmpl": `package {{ .Output.Package }}

type {{ (index .Proto.Services 0).Name }}Service struct{}
`,
		"api.go.tmpl": `package {{ .Output.Package }}

const Route = "{{ (index (index .Proto.Services 0).Methods 0).HTTPPath }}"
`,
		"model.go.tmpl": `package {{ .Output.Package }}

type {{ (index .Proto.Messages 0).Name }}Model struct {
{{- range (index .Proto.Messages 0).Fields }}
	{{ .GoName }} {{ .GoType }}
{{- end }}
}
`,
	}
	for name, content := range templates {
		if err := os.WriteFile(filepath.Join(templateDir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("WriteFile(template %s) error = %v", name, err)
		}
	}

	opts := DefaultOptions()
	opts.Protos = []string{protoPath}
	opts.BusinessDir = dir
	opts.TemplateDir = templateDir
	opts.Targets = []TargetKind{TargetService, TargetAPI, TargetModel}
	opts.TemplateOnly = true
	opts.OutputOverrides = map[TargetKind]string{
		TargetService: "internal/service",
		TargetAPI:     "internal/api",
		TargetModel:   "internal/model",
	}

	if err := Execute(opts, io.Discard); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	checks := []struct {
		path     string
		contains string
	}{
		{buildTemplateOutputPath(opts.BusinessDir, resolveOutputDir(opts, TargetService), protoPath, "_service.gen.go"), "type DemoServiceService struct{}"},
		{buildTemplateOutputPath(opts.BusinessDir, resolveOutputDir(opts, TargetAPI), protoPath, "_api.gen.go"), `const Route = "/v1/demo/sayHello"`},
		{buildTemplateOutputPath(opts.BusinessDir, resolveOutputDir(opts, TargetModel), protoPath, "_model.gen.go"), "type SayHelloReqModel struct"},
	}

	for _, check := range checks {
		content, err := os.ReadFile(check.path)
		if err != nil {
			t.Fatalf("ReadFile(%s) error = %v", check.path, err)
		}
		if !strings.Contains(string(content), check.contains) {
			t.Fatalf("generated file %s missing %q\n%s", check.path, check.contains, string(content))
		}
	}
}

func TestExecuteTemplateTargetsWithBuiltinTemplates(t *testing.T) {
	dir := t.TempDir()
	protoPath := filepath.Join(dir, "protoc", "demo.proto")

	if err := os.MkdirAll(filepath.Dir(protoPath), 0o755); err != nil {
		t.Fatalf("MkdirAll(proto) error = %v", err)
	}

	protoContent := `syntax = "proto3";

package demo.v1;
option go_package = "github.com/example/project/generated/pb/demo/v1;demov1";

service DemoService {}

message SayHelloReq {
  string name = 1;
}`
	if err := os.WriteFile(protoPath, []byte(protoContent), 0o644); err != nil {
		t.Fatalf("WriteFile(proto) error = %v", err)
	}

	opts := DefaultOptions()
	opts.Protos = []string{protoPath}
	opts.BusinessDir = dir
	opts.Targets = []TargetKind{TargetService, TargetAPI, TargetModel}
	opts.TemplateOnly = true
	opts.OutputOverrides = map[TargetKind]string{
		TargetService: "internal/service",
		TargetAPI:     "internal/api",
		TargetModel:   "internal/model",
	}

	if err := Execute(opts, io.Discard); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	checks := []struct {
		path     string
		contains string
	}{
		{buildTemplateOutputPath(opts.BusinessDir, resolveOutputDir(opts, TargetService), protoPath, "_service.gen.go"), "type DemoService struct"},
		{buildTemplateOutputPath(opts.BusinessDir, resolveOutputDir(opts, TargetAPI), protoPath, "_api.gen.go"), "type DemoServiceAPI struct{}"},
		{buildTemplateOutputPath(opts.BusinessDir, resolveOutputDir(opts, TargetModel), protoPath, "_model.gen.go"), "type SayHelloReqModel struct{}"},
	}

	for _, check := range checks {
		content, err := os.ReadFile(check.path)
		if err != nil {
			t.Fatalf("ReadFile(%s) error = %v", check.path, err)
		}
		if !strings.Contains(string(content), check.contains) {
			t.Fatalf("generated file %s missing %q\n%s", check.path, check.contains, string(content))
		}
	}
}

func TestExecuteUsesBuiltInTemplates(t *testing.T) {
	dir := t.TempDir()
	protoPath := filepath.Join(dir, "protoc", "demo.proto")

	if err := os.MkdirAll(filepath.Dir(protoPath), 0o755); err != nil {
		t.Fatalf("MkdirAll(proto) error = %v", err)
	}

	protoContent := `syntax = "proto3";

package demo.v1;
option go_package = "github.com/example/project/generated/pb/demo/v1;demov1";

service DemoService {
  rpc SayHello(SayHelloReq) returns (SayHelloResp);
}

message SayHelloReq {
  string name = 1;
}

message SayHelloResp {
  string message = 1;
}`
	if err := os.WriteFile(protoPath, []byte(protoContent), 0o644); err != nil {
		t.Fatalf("WriteFile(proto) error = %v", err)
	}

	opts := DefaultOptions()
	opts.Protos = []string{protoPath}
	opts.BusinessDir = dir
	opts.Targets = []TargetKind{TargetService}
	opts.TemplateOnly = true

	if err := Execute(opts, io.Discard); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	renderedPath := buildTemplateOutputPath(opts.BusinessDir, resolveOutputDir(opts, TargetService), protoPath, "_service.gen.go")
	content, err := os.ReadFile(renderedPath)
	if err != nil {
		t.Fatalf("ReadFile(%s) error = %v", renderedPath, err)
	}
	if !strings.Contains(string(content), "type DemoService struct") {
		t.Fatalf("built-in template output missing service type:\n%s", string(content))
	}
	if !strings.Contains(string(content), "func (s *DemoService) SayHello(") {
		t.Fatalf("built-in template output missing service method:\n%s", string(content))
	}
}
