package pathx

import (
	"os"
	"path/filepath"
	"testing"

	versioninfo "goctlx/internal"
)

func TestGetTemplateDirWithCustomHomeUsesVersionedTemplatesWhenPresent(t *testing.T) {
	RegisterGoctlHome("")
	t.Cleanup(func() {
		RegisterGoctlHome("")
	})

	home := t.TempDir()
	RegisterGoctlHome(home)

	want := filepath.Join(home, versioninfo.Version, "model")
	if err := MkdirIfNotExist(want); err != nil {
		t.Fatalf("MkdirIfNotExist() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(want, "model.tpl"), []byte("custom"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	got, err := GetTemplateDir("model")
	if err != nil {
		t.Fatalf("GetTemplateDir() error = %v", err)
	}
	if got != want {
		t.Fatalf("GetTemplateDir() = %q, want %q", got, want)
	}
}

func TestGetTemplateDirWithCustomHomeFallsBackToLegacyDir(t *testing.T) {
	RegisterGoctlHome("")
	t.Cleanup(func() {
		RegisterGoctlHome("")
	})

	home := t.TempDir()
	RegisterGoctlHome(home)

	versioned := filepath.Join(home, versioninfo.Version, "model")
	if err := MkdirIfNotExist(versioned); err != nil {
		t.Fatalf("MkdirIfNotExist() error = %v", err)
	}

	got, err := GetTemplateDir("model")
	if err != nil {
		t.Fatalf("GetTemplateDir() error = %v", err)
	}

	want := filepath.Join(home, "model")
	if got != want {
		t.Fatalf("GetTemplateDir() = %q, want %q", got, want)
	}
}

func TestGetTemplateDirWithDefaultHomeUsesVersionedDir(t *testing.T) {
	RegisterGoctlHome("")
	t.Cleanup(func() {
		RegisterGoctlHome("")
	})

	home := t.TempDir()
	t.Setenv("HOME", home)

	got, err := GetTemplateDir("model")
	if err != nil {
		t.Fatalf("GetTemplateDir() error = %v", err)
	}

	want := filepath.Join(home, goctlDir, versioninfo.Version, "model")
	if got != want {
		t.Fatalf("GetTemplateDir() = %q, want %q", got, want)
	}
}
