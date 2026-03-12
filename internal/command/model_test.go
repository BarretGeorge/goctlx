package command

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	modelmongo "goctlx/internal/generator/model/mongo"
	"goctlx/internal/modelsql"
)

func TestRunModelMySQLDatasourceInvokesEmbeddedGenerator(t *testing.T) {
	previousExecute := executeMySQLDataSource
	t.Cleanup(func() {
		executeMySQLDataSource = previousExecute
	})

	var got modelMySQLDataSourceOptions
	executeMySQLDataSource = func(opts modelMySQLDataSourceOptions) error {
		got = opts
		return nil
	}

	stdout := &strings.Builder{}
	stderr := &strings.Builder{}
	code := Run([]string{
		"model",
		"mysql",
		"datasource",
		`-url=user:pass@tcp(127.0.0.1:3306)/demo`,
		`-table=user,profile`,
		`-t=audit_log`,
		`-dir=gen`,
		`-cache=true`,
		`--style=go_zero`,
		`--home=tpl`,
		`--strict`,
		`-i=deleted_at,deleted_by`,
	}, stdout, stderr)
	if code != 0 {
		t.Fatalf("Run() exit code = %d, want 0; stderr=%q", code, stderr.String())
	}

	want := modelMySQLDataSourceOptions{
		URL:    `user:pass@tcp(127.0.0.1:3306)/demo`,
		Tables: []string{"user,profile", "audit_log"},
		Dir:    "gen",
		Style:  "go_zero",
		Home:   "tpl",
		Cache:  true,
		Strict: true,
		IgnoreColumns: []string{
			"create_at",
			"created_at",
			"create_time",
			"update_at",
			"updated_at",
			"update_time",
			"deleted_at,deleted_by",
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("executeMySQLDataSource() options = %#v, want %#v", got, want)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
}

func TestRunModelMySQLDatasourceHelpDoesNotInvokeGenerator(t *testing.T) {
	previousExecute := executeMySQLDataSource
	t.Cleanup(func() {
		executeMySQLDataSource = previousExecute
	})

	executeMySQLDataSource = func(opts modelMySQLDataSourceOptions) error {
		t.Fatal("executeMySQLDataSource should not be called for help")
		return nil
	}

	stdout := &strings.Builder{}
	stderr := &strings.Builder{}
	code := Run([]string{"model", "mysql", "datasource", "--help"}, stdout, stderr)
	if code != 0 {
		t.Fatalf("Run() exit code = %d, want 0", code)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	if !strings.Contains(stdout.String(), "Generate model from datasource") {
		t.Fatalf("stdout = %q, want datasource help", stdout.String())
	}
}

func TestRunModelMySQLDatasourceRequiresURL(t *testing.T) {
	stdout := &strings.Builder{}
	stderr := &strings.Builder{}

	code := Run([]string{"model", "mysql", "datasource", "-table=user"}, stdout, stderr)
	if code != 2 {
		t.Fatalf("Run() exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "missing -url") {
		t.Fatalf("stderr = %q, want missing url message", stderr.String())
	}
}

func TestRunModelMySQLDatasourceWithoutTableUsesAllTables(t *testing.T) {
	previousExecute := executeMySQLDataSource
	t.Cleanup(func() {
		executeMySQLDataSource = previousExecute
	})

	var got modelMySQLDataSourceOptions
	executeMySQLDataSource = func(opts modelMySQLDataSourceOptions) error {
		got = opts
		return nil
	}

	stdout := &strings.Builder{}
	stderr := &strings.Builder{}
	code := Run([]string{
		"model",
		"mysql",
		"datasource",
		`-url=user:pass@tcp(127.0.0.1:3306)/demo`,
		`-dir=gen`,
	}, stdout, stderr)
	if code != 0 {
		t.Fatalf("Run() exit code = %d, want 0; stderr=%q", code, stderr.String())
	}
	if len(got.Tables) != 0 {
		t.Fatalf("executeMySQLDataSource() tables = %#v, want empty for all tables", got.Tables)
	}
	if got.URL != `user:pass@tcp(127.0.0.1:3306)/demo` {
		t.Fatalf("executeMySQLDataSource() url = %q, want datasource url", got.URL)
	}
}

func TestRunLocalMySQLDataSourceMapsOptions(t *testing.T) {
	previousGenerate := generateMySQLDataSource
	t.Cleanup(func() {
		generateMySQLDataSource = previousGenerate
	})

	generateMySQLDataSource = func(opts modelsql.DataSourceOptions) error {
		want := modelsql.DataSourceOptions{
			URL:           "dsn",
			Tables:        []string{"user", "role"},
			Dir:           "gen",
			Style:         "go_zero",
			Home:          "tpl",
			Remote:        "repo",
			Branch:        "main",
			Cache:         true,
			Idea:          true,
			Strict:        true,
			IgnoreColumns: []string{"foo", "bar"},
		}
		if !reflect.DeepEqual(opts, want) {
			t.Fatalf("generateMySQLDataSource() opts = %#v, want %#v", opts, want)
		}
		return nil
	}

	err := runLocalMySQLDataSource(modelMySQLDataSourceOptions{
		URL:           "dsn",
		Tables:        []string{"user", "role"},
		Dir:           "gen",
		Style:         "go_zero",
		Home:          "tpl",
		Remote:        "repo",
		Branch:        "main",
		Cache:         true,
		Idea:          true,
		Strict:        true,
		IgnoreColumns: []string{"foo", "bar"},
	})
	if err != nil {
		t.Fatalf("runEmbeddedMySQLDataSource() error = %v", err)
	}
}

func TestRunModelMongoInvokesEmbeddedGenerator(t *testing.T) {
	previousExecute := executeMongoModel
	t.Cleanup(func() {
		executeMongoModel = previousExecute
	})

	var got modelMongoOptions
	executeMongoModel = func(opts modelMongoOptions) error {
		got = opts
		return nil
	}

	stdout := &strings.Builder{}
	stderr := &strings.Builder{}
	code := Run([]string{
		"model",
		"mongo",
		`-type=User,Profile`,
		`-t=AuditLog`,
		`-dir=gen`,
		`-cache=true`,
		`--easy`,
		`--style=go_zero`,
		`--home=tpl`,
	}, stdout, stderr)
	if code != 0 {
		t.Fatalf("Run() exit code = %d, want 0; stderr=%q", code, stderr.String())
	}

	want := modelMongoOptions{
		Types: []string{"User,Profile", "AuditLog"},
		Dir:   "gen",
		Style: "go_zero",
		Home:  "tpl",
		Cache: true,
		Easy:  true,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("executeMongoModel() options = %#v, want %#v", got, want)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
}

func TestRunModelMongoHelpDoesNotInvokeGenerator(t *testing.T) {
	previousExecute := executeMongoModel
	t.Cleanup(func() {
		executeMongoModel = previousExecute
	})

	executeMongoModel = func(opts modelMongoOptions) error {
		t.Fatal("executeMongoModel should not be called for help")
		return nil
	}

	stdout := &strings.Builder{}
	stderr := &strings.Builder{}
	code := Run([]string{"model", "mongo", "--help"}, stdout, stderr)
	if code != 0 {
		t.Fatalf("Run() exit code = %d, want 0", code)
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	if !strings.Contains(stdout.String(), "Generate mongo model") {
		t.Fatalf("stdout = %q, want mongo help", stdout.String())
	}
}

func TestRunModelMongoRequiresType(t *testing.T) {
	stdout := &strings.Builder{}
	stderr := &strings.Builder{}

	code := Run([]string{"model", "mongo", "-dir=model"}, stdout, stderr)
	if code != 2 {
		t.Fatalf("Run() exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "missing -type") {
		t.Fatalf("stderr = %q, want missing type message", stderr.String())
	}
}

func TestRunLocalMongoModelMapsOptions(t *testing.T) {
	previousGenerate := generateMongoModel
	t.Cleanup(func() {
		generateMongoModel = previousGenerate
	})

	generateMongoModel = func(opts modelmongo.Options) error {
		want := modelmongo.Options{
			Types:  []string{"User", "Profile"},
			Dir:    "gen",
			Style:  "go_zero",
			Home:   "tpl",
			Remote: "repo",
			Branch: "main",
			Cache:  true,
			Easy:   true,
		}
		if !reflect.DeepEqual(opts, want) {
			t.Fatalf("generateMongoModel() opts = %#v, want %#v", opts, want)
		}
		return nil
	}

	err := runLocalMongoModel(modelMongoOptions{
		Types:  []string{"User", "Profile"},
		Dir:    "gen",
		Style:  "go_zero",
		Home:   "tpl",
		Remote: "repo",
		Branch: "main",
		Cache:  true,
		Easy:   true,
	})
	if err != nil {
		t.Fatalf("runLocalMongoModel() error = %v", err)
	}
}

func TestRunModelMongoGeneratesFiles(t *testing.T) {
	dir := t.TempDir()

	stdout := &strings.Builder{}
	stderr := &strings.Builder{}
	code := Run([]string{
		"model",
		"mongo",
		"-type=User",
		"-dir=" + dir,
		"--style=go_zero",
		"--easy",
	}, stdout, stderr)
	if code != 0 {
		t.Fatalf("Run() exit code = %d, want 0; stderr=%q", code, stderr.String())
	}

	checks := []struct {
		path     string
		contains string
	}{
		{filepath.Join(dir, "user_types.go"), "type User struct"},
		{filepath.Join(dir, "user_model.go"), "const UserCollectionName = \"user\""},
		{filepath.Join(dir, "user_model_gen.go"), "type userModel interface"},
		{filepath.Join(dir, "error.go"), "ErrInvalidObjectId"},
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
