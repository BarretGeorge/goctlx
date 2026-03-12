package mongo

import (
	"fmt"

	builtintpl "goctlx/internal/generator/model/mongo/templates"
	"goctlx/internal/modelsql/util/pathx"
)

const (
	category                = "mongo"
	modelTemplateFile       = "model.go.tpl"
	modelCustomTemplateFile = "model_custom.go.tpl"
	typesTemplateFile       = "types.go.tpl"
	errorTemplateFile       = "error.go.tpl"
)

var templates = map[string]string{
	modelTemplateFile:       builtintpl.MustRead(modelTemplateFile),
	modelCustomTemplateFile: builtintpl.MustRead(modelCustomTemplateFile),
	typesTemplateFile:       builtintpl.MustRead(typesTemplateFile),
	errorTemplateFile:       builtintpl.MustRead(errorTemplateFile),
}

func Category() string {
	return category
}

func LoadTemplate(name string) (string, error) {
	content, ok := templates[name]
	if !ok {
		return "", fmt.Errorf("%s: no such file name", name)
	}

	return pathx.LoadTemplate(category, name, content)
}

func Clean() error {
	return pathx.Clean(category)
}

func GenTemplates() error {
	return pathx.InitTemplates(category, templates)
}

func RevertTemplate(name string) error {
	content, ok := templates[name]
	if !ok {
		return fmt.Errorf("%s: no such file name", name)
	}

	return pathx.CreateTemplate(category, name, content)
}

func Update() error {
	if err := Clean(); err != nil {
		return err
	}

	return pathx.InitTemplates(category, templates)
}
