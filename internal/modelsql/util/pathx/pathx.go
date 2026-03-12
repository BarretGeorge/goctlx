package pathx

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	versioninfo "goctlx/internal"
)

const (
	NL       = "\n"
	goctlDir = ".goctl"
)

var goctlHome string

func RegisterGoctlHome(home string) {
	goctlHome = strings.TrimSpace(home)
}

func GetGoctlHome() (home string, err error) {
	defer func() {
		if err != nil {
			return
		}

		info, statErr := os.Stat(home)
		if statErr == nil && !info.IsDir() {
			if renameErr := os.Rename(home, home+".old"); renameErr != nil {
				err = renameErr
				return
			}
			err = MkdirIfNotExist(home)
		}
	}()

	if goctlHome != "" {
		return goctlHome, nil
	}

	return GetDefaultGoctlHome()
}

func GetDefaultGoctlHome() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, goctlDir), nil
}

func MkdirIfNotExist(dir string) error {
	if strings.TrimSpace(dir) == "" {
		return nil
	}

	if _, err := os.Stat(dir); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	return os.MkdirAll(dir, 0o755)
}

func FileExists(file string) bool {
	_, err := os.Stat(file)
	return err == nil
}

func GetTemplateDir(category string) (string, error) {
	home, err := GetGoctlHome()
	if err != nil {
		return "", err
	}

	if home == goctlHome {
		versioned := filepath.Join(home, versioninfo.Version, category)
		if hasTemplateFiles(versioned) {
			return versioned, nil
		}
		return filepath.Join(home, category), nil
	}

	return filepath.Join(home, versioninfo.Version, category), nil
}

func InitTemplates(category string, templates map[string]string) error {
	dir, err := GetTemplateDir(category)
	if err != nil {
		return err
	}
	if err := MkdirIfNotExist(dir); err != nil {
		return err
	}

	for name, content := range templates {
		if err := createTemplate(filepath.Join(dir, name), content, false); err != nil {
			return err
		}
	}

	return nil
}

func CreateTemplate(category, name, content string) error {
	dir, err := GetTemplateDir(category)
	if err != nil {
		return err
	}
	if err := MkdirIfNotExist(dir); err != nil {
		return err
	}
	return createTemplate(filepath.Join(dir, name), content, true)
}

func Clean(category string) error {
	dir, err := GetTemplateDir(category)
	if err != nil {
		return err
	}
	return os.RemoveAll(dir)
}

func LoadTemplate(category, file, builtin string) (string, error) {
	dir, err := GetTemplateDir(category)
	if err != nil {
		return "", err
	}

	filename := filepath.Join(dir, file)
	if !FileExists(filename) {
		return builtin, nil
	}

	content, err := os.ReadFile(filename)
	if err != nil {
		return "", err
	}

	return string(content), nil
}

func createTemplate(filename, content string, force bool) error {
	if FileExists(filename) && !force {
		return nil
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString(content)
	return err
}

func hasTemplateFiles(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if info.Size() > 0 {
			return true
		}
	}

	return false
}
