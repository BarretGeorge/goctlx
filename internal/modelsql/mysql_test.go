package modelsql

import (
	"path/filepath"
	"strings"
	"testing"

	versioninfo "goctlx/internal"
	"goctlx/internal/modelsql/util/pathx"
)

func TestTablePatternsMatchAllWhenEmpty(t *testing.T) {
	patterns := parseTablePatterns(nil)
	if !patterns.Match("user") {
		t.Fatal("Match() = false, want true when no -table is provided")
	}
}

func TestGenerateMySQLDataSourceClearsTemplateHomeWhenHomeIsOmitted(t *testing.T) {
	pathx.RegisterGoctlHome("")
	t.Cleanup(func() {
		pathx.RegisterGoctlHome("")
	})

	defaultHome := t.TempDir()
	t.Setenv("HOME", defaultHome)

	pathx.RegisterGoctlHome(filepath.Join(t.TempDir(), "custom-home"))

	err := GenerateMySQLDataSource(DataSourceOptions{
		Remote: "https://example.com/template.git",
	})
	if err == nil {
		t.Fatal("GenerateMySQLDataSource() error = nil, want unsupported remote error")
	}
	if !strings.Contains(err.Error(), "--remote is not supported") {
		t.Fatalf("GenerateMySQLDataSource() error = %q, want unsupported remote error", err)
	}

	got, err := pathx.GetTemplateDir("model")
	if err != nil {
		t.Fatalf("GetTemplateDir() error = %v", err)
	}

	want := filepath.Join(defaultHome, ".goctl", versioninfo.Version, "model")
	if got != want {
		t.Fatalf("GetTemplateDir() = %q, want %q", got, want)
	}
}
