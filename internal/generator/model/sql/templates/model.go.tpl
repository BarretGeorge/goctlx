package {{ .Output.Package }}

type {{ if .Proto.Messages }}{{ (index .Proto.Messages 0).Name }}{{ else }}{{ camel .Proto.Name }}{{ end }}Model struct{}
