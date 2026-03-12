package mongo

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNormalizeTypesSplitsAndDeduplicates(t *testing.T) {
	got := normalizeTypes([]string{"User,Profile", "Profile", "AuditLog"})
	want := []string{"User", "Profile", "AuditLog"}

	if len(got) != len(want) {
		t.Fatalf("normalizeTypes() len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("normalizeTypes()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestGenerateCreatesMongoModelFiles(t *testing.T) {
	dir := t.TempDir()

	err := Generate(Options{
		Types: []string{"UserProfile"},
		Dir:   dir,
		Style: "go_zero",
		Cache: true,
		Easy:  true,
	})
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	checks := []struct {
		path     string
		contains string
	}{
		{filepath.Join(dir, "user_profile_types.go"), "type UserProfile struct"},
		{filepath.Join(dir, "user_profile_model.go"), "const UserProfileCollectionName = \"user_profile\""},
		{filepath.Join(dir, "user_profile_model_gen.go"), "\"github.com/zeromicro/go-zero/core/stores/monc\""},
		{filepath.Join(dir, "error.go"), "ErrNotFound"},
	}

	for _, check := range checks {
		content, readErr := os.ReadFile(check.path)
		if readErr != nil {
			t.Fatalf("ReadFile(%s) error = %v", check.path, readErr)
		}
		if !strings.Contains(string(content), check.contains) {
			t.Fatalf("generated file %s missing %q\n%s", check.path, check.contains, string(content))
		}
	}
}

func TestGenerateRejectsMissingTypes(t *testing.T) {
	err := Generate(Options{Dir: t.TempDir(), Style: "go_zero"})
	if err == nil {
		t.Fatal("Generate() error = nil, want missing type")
	}
	if !strings.Contains(err.Error(), "missing -type") {
		t.Fatalf("Generate() error = %q, want missing -type", err)
	}
}
