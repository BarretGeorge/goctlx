package {{ .Output.Package }}

import (
	"context"

	"apps/app/services/core/user/internal/svc"
	{{ .Proto.GoPackageName }} "{{ .Proto.GoPackageImportPath }}"
)

{{- if .Method.Comment }}
// {{ .Method.Name }}Logic {{ .Method.Comment }}
{{- else if .Service.Comment }}
// {{ .Method.Name }}Logic {{ .Service.Comment }}
{{- else }}
// {{ .Method.Name }}Logic handles {{ if .Method.HTTPMethod }}{{ .Method.HTTPMethod }} {{ end }}{{ .Method.HTTPPath }}
{{- end }}
type {{ .Method.Name }}Logic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

{{- if .Method.Comment }}
// New{{ .Method.Name }}Logic {{ .Method.Comment }}
{{- else if .Service.Comment }}
// New{{ .Method.Name }}Logic {{ .Service.Comment }}
{{- else }}
// New{{ .Method.Name }}Logic returns a {{ .Method.Name }} logic instance.
{{- end }}
func New{{ .Method.Name }}Logic(ctx context.Context, svcCtx *svc.ServiceContext) *{{ .Method.Name }}Logic {
	return &{{ .Method.Name }}Logic{
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

{{- if .Method.Comment }}
// {{ .Method.Name }} {{ .Method.Comment }}
{{- else if .Service.Comment }}
// {{ .Method.Name }} {{ .Service.Comment }}
{{- else if .Method.HTTPPath }}
// {{ .Method.Name }} handles {{ if .Method.HTTPMethod }}{{ .Method.HTTPMethod }} {{ end }}{{ .Method.HTTPPath }}.
{{- else }}
// {{ .Method.Name }} executes the {{ .Method.Name }} RPC.
{{- end }}
func (s *{{ .Method.Name }}Logic) {{ .Method.Name }}(ctx context.Context, req *{{ .Proto.GoPackageName }}.{{ .Method.RequestTypeName }}) (*{{ .Proto.GoPackageName }}.{{ .Method.ResponseTypeName }}, error) {
	return nil, nil
}
