package {{ .Output.Package }}

type {{ if .Proto.Services }}{{ (index .Proto.Services 0).Name }}{{ else }}{{ camel .Proto.Name }}{{ end }}API struct{}
