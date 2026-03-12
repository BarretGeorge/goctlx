package generator

import (
	"fmt"
	"path/filepath"
	"strings"
)

type TargetKind string

const (
	TargetPB      TargetKind = "pb"
	TargetGateway TargetKind = "gateway"
	TargetService TargetKind = "service"
	TargetAPI     TargetKind = "api"
	TargetModel   TargetKind = "model"
)

type targetDefinition struct {
	Kind           TargetKind
	DefaultOut     string
	DefaultSuffix  string
	DefaultTmpl    string
	BuiltinTmpl    string
	TemplateDriven bool
}

var targetOrder = []TargetKind{
	TargetPB,
	TargetGateway,
	TargetService,
	TargetAPI,
	TargetModel,
}

var targetDefinitions = map[TargetKind]targetDefinition{
	TargetPB: {
		Kind:       TargetPB,
		DefaultOut: filepath.Clean("generated/pb"),
	},
	TargetGateway: {
		Kind:       TargetGateway,
		DefaultOut: filepath.Clean("generated/pb"),
	},
	TargetService: {
		Kind:           TargetService,
		DefaultOut:     filepath.Clean("internal/service"),
		DefaultSuffix:  "_service.gen.go",
		DefaultTmpl:    "service.go.tmpl",
		BuiltinTmpl:    "service/templates/service.go.tpl",
		TemplateDriven: true,
	},
	TargetAPI: {
		Kind:           TargetAPI,
		DefaultOut:     filepath.Clean("internal/api"),
		DefaultSuffix:  "_api.gen.go",
		DefaultTmpl:    "api.go.tmpl",
		BuiltinTmpl:    "api/templates/api.go.tpl",
		TemplateDriven: true,
	},
	TargetModel: {
		Kind:           TargetModel,
		DefaultOut:     filepath.Clean("internal/model"),
		DefaultSuffix:  "_model.gen.go",
		DefaultTmpl:    "model.go.tmpl",
		BuiltinTmpl:    "model/sql/templates/model.go.tpl",
		TemplateDriven: true,
	},
}

func DefaultTargetKinds() []TargetKind {
	out := make([]TargetKind, len(targetOrder))
	copy(out, targetOrder)
	return out
}

func DefaultTargetKindsCSV() string {
	return joinTargetKinds(DefaultTargetKinds())
}

func ValidTargetKindsCSV() string {
	return joinTargetKinds(targetOrder)
}

func ParseTargetKind(value string) (TargetKind, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "pb", "proto", "grpc":
		return TargetPB, nil
	case "gateway", "gw":
		return TargetGateway, nil
	case "service", "svc":
		return TargetService, nil
	case "api", "http":
		return TargetAPI, nil
	case "model", "entity":
		return TargetModel, nil
	default:
		return "", fmt.Errorf("unsupported target %q", value)
	}
}

func ParseTargetKinds(values []string) ([]TargetKind, error) {
	seen := map[TargetKind]struct{}{}
	out := make([]TargetKind, 0, len(values))

	appendTarget := func(target TargetKind) {
		if _, ok := seen[target]; ok {
			return
		}
		seen[target] = struct{}{}
		out = append(out, target)
	}

	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			continue
		}

		for _, item := range strings.Split(value, ",") {
			item = strings.TrimSpace(item)
			if item == "" {
				continue
			}
			if strings.EqualFold(item, "all") {
				for _, target := range targetOrder {
					appendTarget(target)
				}
				continue
			}

			target, err := ParseTargetKind(item)
			if err != nil {
				return nil, err
			}
			appendTarget(target)
		}
	}

	return out, nil
}

func lookupTarget(kind TargetKind) (targetDefinition, bool) {
	def, ok := targetDefinitions[kind]
	return def, ok
}

func joinTargetKinds(values []TargetKind) string {
	parts := make([]string, 0, len(values))
	for _, value := range values {
		parts = append(parts, string(value))
	}
	return strings.Join(parts, ",")
}

func resolveOutputDir(opts Options, kind TargetKind) string {
	if value, ok := opts.OutputOverrides[kind]; ok {
		return resolveBusinessPath(opts.BusinessDir, value)
	}

	def, _ := lookupTarget(kind)
	return resolveBusinessPath(opts.BusinessDir, def.DefaultOut)
}

func resolveSuffix(opts Options, kind TargetKind) string {
	if value, ok := opts.SuffixOverrides[kind]; ok {
		return value
	}

	def, _ := lookupTarget(kind)
	return def.DefaultSuffix
}

func resolveTemplatePath(opts Options, kind TargetKind) string {
	if value, ok := opts.TemplateOverrides[kind]; ok {
		return resolveBusinessPath(opts.BusinessDir, value)
	}

	def, _ := lookupTarget(kind)
	if !def.TemplateDriven || strings.TrimSpace(opts.TemplateDir) == "" {
		return ""
	}

	return resolveBusinessPath(opts.BusinessDir, filepath.Join(opts.TemplateDir, def.DefaultTmpl))
}

func resolveBusinessPath(businessDir, value string) string {
	if value == "" {
		return ""
	}
	if filepath.IsAbs(value) {
		return filepath.Clean(value)
	}
	base := businessDir
	if strings.TrimSpace(base) == "" {
		base = "."
	}
	return filepath.Clean(filepath.Join(base, value))
}

func selectedTemplateTargets(opts Options) []TargetKind {
	out := make([]TargetKind, 0, len(opts.Targets))
	for _, target := range opts.Targets {
		def, _ := lookupTarget(target)
		if def.TemplateDriven {
			out = append(out, target)
		}
	}
	return out
}

func selectedProtocTargets(opts Options) []TargetKind {
	out := make([]TargetKind, 0, 2)
	for _, target := range opts.Targets {
		if target == TargetPB || target == TargetGateway {
			out = append(out, target)
		}
	}
	return out
}

func hasTarget(opts Options, kind TargetKind) bool {
	for _, target := range opts.Targets {
		if target == kind {
			return true
		}
	}
	return false
}
