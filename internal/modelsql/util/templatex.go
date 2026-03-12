package util

import (
	"bytes"
	"fmt"
	goformat "go/format"
	"os"
	"text/template"

	"goctlx/internal/modelsql/util/pathx"
)

const regularPerm = 0o666

type DefaultTemplate struct {
	name  string
	text  string
	goFmt bool
}

func With(name string) *DefaultTemplate {
	return &DefaultTemplate{name: name}
}

func (t *DefaultTemplate) Parse(text string) *DefaultTemplate {
	t.text = text
	return t
}

func (t *DefaultTemplate) GoFmt(format bool) *DefaultTemplate {
	t.goFmt = format
	return t
}

func (t *DefaultTemplate) SaveTo(data any, path string, forceUpdate bool) error {
	if pathx.FileExists(path) && !forceUpdate {
		return nil
	}

	output, err := t.Execute(data)
	if err != nil {
		return err
	}

	return os.WriteFile(path, output.Bytes(), regularPerm)
}

func (t *DefaultTemplate) Execute(data any) (*bytes.Buffer, error) {
	parsed, err := template.New(t.name).Parse(t.text)
	if err != nil {
		return nil, fmt.Errorf("template parse error: %w", err)
	}

	buf := new(bytes.Buffer)
	if err := parsed.Execute(buf, data); err != nil {
		return nil, fmt.Errorf("template execute error: %w", err)
	}

	if !t.goFmt {
		return buf, nil
	}

	formatted, err := goformat.Source(buf.Bytes())
	if err != nil {
		return nil, fmt.Errorf("go format error: %w", err)
	}

	buf.Reset()
	buf.Write(formatted)
	return buf, nil
}
