package {{ .Output.Package }}

{{- if .Proto.HasServiceMethods }}
import (
	"context"

	"apps/app/services/core/user/internal/svc"
	{{ .Proto.GoPackageName }} "{{ .Proto.GoPackageImportPath }}"
)
{{ end }}

{{- if .Proto.Services }}
{{- range $service := .Proto.Services }}
type {{ $service.Name }} struct{
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// New{{ $service.Name }} new a {{ $service.Name }} service.
func New{{ $service.Name }}(ctx context.Context, svcCtx *svc.ServiceContext) *{{ $service.Name }} {
	return &{{ $service.Name }} {
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

{{- range $method := $service.Methods }}
{{- if $method.HTTPPath }}
// {{ $method.Name }}
{{- end }}
func (s *{{ $service.Name }}) {{ $method.Name }}(ctx context.Context, req *{{ $.Proto.GoPackageName }}.{{ $method.RequestTypeName }}) (*{{ $.Proto.GoPackageName }}.{{ $method.ResponseTypeName }}, error) {
	return nil, nil
}

{{- end }}
{{- end }}
{{- else }}
type {{ camel .Proto.Name }} struct{}
{{- end }}
