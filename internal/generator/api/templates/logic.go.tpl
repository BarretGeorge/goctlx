package {{ .GroupPackage }}

import (
	"context"

	"{{ .ServiceCtxImport }}"
	pb "{{ .Proto.GoPackageImportPath }}"
)

{{- if .ServiceComment }}
// {{ .LogicName }} {{ .ServiceComment }}
{{- else }}
// {{ .LogicName }} handles {{ .Service.Name }} API requests.
{{- end }}
type {{ .LogicName }} struct {
	svcCtx *svc.ServiceContext
}

{{- if .ServiceComment }}
// New{{ .LogicName }} {{ .ServiceComment }}
{{- else }}
// New{{ .LogicName }} creates a new {{ .LogicName }} instance.
{{- end }}
func New{{ .LogicName }}(svcCtx *svc.ServiceContext) *{{ .LogicName }} {
	return &{{ .LogicName }}{
		svcCtx: svcCtx,
	}
}
{{- range .Methods }}

{{- if .Comment }}
// {{ .Name }} {{ .Comment }}
{{- else }}
// {{ .Name }} handles {{ .HTTPMethod }} {{ .HTTPPath }}.
{{- end }}
func (l *{{ $.LogicName }}) {{ .Name }}(ctx context.Context, req *pb.{{ .RequestTypeName }}) (*pb.{{ .ResponseTypeName }}, error) {
	_ = ctx
	_ = req
	return &pb.{{ .ResponseTypeName }}{}, nil
}
{{- end }}
