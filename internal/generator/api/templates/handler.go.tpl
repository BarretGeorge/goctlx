package {{ .GroupPackage }}

import (
	"encoding/json"
	"io"
	"net/http"
	{{- if .UsesStrconv }}
	"strconv"
	{{- end }}

	{{ .LogicImportAlias }} "{{ .LogicImportPath }}"
	"{{ .ServiceCtxImport }}"
	pb "{{ .Proto.GoPackageImportPath }}"
)

{{- if .Method.Comment }}
// {{ .Method.Name }}Handler {{ .Method.Comment }}
{{- else }}
// {{ .Method.Name }}Handler handles {{ .Method.HTTPMethod }} {{ .Method.HTTPPath }}.
{{- end }}
func {{ .Method.Name }}Handler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req := &pb.{{ .Method.RequestTypeName }}{}
		{{- if ne .Method.HTTPMethod "GET" }}
		defer r.Body.Close()
		if err := json.NewDecoder(r.Body).Decode(req); err != nil && err != io.EOF {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		{{- else }}
		{{- range .Method.PathBindings }}
		if value := r.PathValue("{{ .Param }}"); value != "" {
			{{- if eq .GoType "string" }}
			req.{{ .GoField }} = value
			{{- else if eq .GoType "int32" }}
			parsed, err := strconv.ParseInt(value, 10, 32)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			req.{{ .GoField }} = int32(parsed)
			{{- else if eq .GoType "int64" }}
			parsed, err := strconv.ParseInt(value, 10, 64)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			req.{{ .GoField }} = parsed
			{{- else if eq .GoType "uint32" }}
			parsed, err := strconv.ParseUint(value, 10, 32)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			req.{{ .GoField }} = uint32(parsed)
			{{- else if eq .GoType "uint64" }}
			parsed, err := strconv.ParseUint(value, 10, 64)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			req.{{ .GoField }} = parsed
			{{- else if eq .GoType "bool" }}
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			req.{{ .GoField }} = parsed
			{{- else }}
			_ = value
			{{- end }}
		}
		{{- end }}
		{{- end }}

		logic := {{ .LogicImportAlias }}.New{{ .LogicName }}(svcCtx)
		resp, err := logic.{{ .Method.Name }}(r.Context(), req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
}
