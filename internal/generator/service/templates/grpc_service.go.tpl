package {{ .Output.Package }}

import (
	"context"

	"apps/app/services/core/user/internal/svc"
	{{ .Proto.GoPackageName }} "{{ .Proto.GoPackageImportPath }}"
)

{{- if .Service.Comment }}
// {{ .Service.Name }} {{ .Service.Comment }}
{{- end }}
type {{ .Service.Name }} struct {
	{{ .Proto.GoPackageName }}.Unimplemented{{ .Service.Name }}Server
	svcCtx *svc.ServiceContext
}

{{- if .Service.Comment }}
// New{{ .Service.Name }} {{ .Service.Comment }}
{{- else }}
// New{{ .Service.Name }} creates a new {{ .Service.Name }} service.
{{- end }}
func New{{ .Service.Name }}(svcCtx *svc.ServiceContext) *{{ .Service.Name }} {
	return &{{ .Service.Name }}{
		svcCtx: svcCtx,
	}
}

{{- range .Service.Methods }}
{{- if .Comment }}
// {{ .Name }} {{ .Comment }}
{{- else }}
// {{ .Name }} handles the {{ .Name }} RPC.
{{- end }}
func (s *{{ $.Service.Name }}) {{ .Name }}(ctx context.Context, in *{{ $.Proto.GoPackageName }}.{{ .RequestTypeName }}) (*{{ $.Proto.GoPackageName }}.{{ .ResponseTypeName }}, error) {
	logic := New{{ .Name }}Logic(ctx, s.svcCtx)
	return logic.{{ .Name }}(ctx, in)
}

{{- end }}
