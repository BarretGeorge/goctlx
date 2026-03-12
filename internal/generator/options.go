package generator

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

type Options struct {
	Protos                      []string
	ProtoPaths                  []string
	Targets                     []TargetKind
	BusinessDir                 string
	TemplateDir                 string
	TemplateOverrides           map[TargetKind]string
	OutputOverrides             map[TargetKind]string
	SuffixOverrides             map[TargetKind]string
	Paths                       string
	RequireUnimplementedServers bool
	GenerateUnboundMethods      bool
	StandaloneGateway           bool
	TemplateOnly                bool
	DryRun                      bool
}

func DefaultOptions() Options {
	return Options{
		Targets:           DefaultTargetKinds(),
		BusinessDir:       ".",
		TemplateDir:       "",
		TemplateOverrides: map[TargetKind]string{},
		OutputOverrides:   map[TargetKind]string{},
		SuffixOverrides:   map[TargetKind]string{},
		Paths:             "source_relative",
	}
}

func (o Options) Validate() error {
	if len(o.Protos) == 0 {
		return errors.New("at least one .proto file is required")
	}
	for _, proto := range o.Protos {
		if filepath.Ext(proto) != ".proto" {
			return fmt.Errorf("unsupported proto file %q", proto)
		}
	}

	if len(o.Targets) == 0 {
		return errors.New("at least one target is required")
	}
	for _, target := range o.Targets {
		if _, ok := lookupTarget(target); !ok {
			return fmt.Errorf("unsupported target %q", target)
		}
	}

	switch o.Paths {
	case "source_relative", "import":
	default:
		return fmt.Errorf("unsupported paths mode %q", o.Paths)
	}

	for _, target := range o.Targets {
		def, _ := lookupTarget(target)
		if outputDir := resolveOutputDir(o, target); strings.TrimSpace(outputDir) == "" {
			return fmt.Errorf("output directory for target %q cannot be empty", target)
		}
		if def.TemplateDriven {
			if suffix := resolveSuffix(o, target); strings.TrimSpace(suffix) == "" {
				return fmt.Errorf("suffix for target %q cannot be empty", target)
			}
		}
	}

	if o.TemplateOnly && len(selectedTemplateTargets(o)) == 0 {
		return errors.New("template_only requires at least one template target")
	}

	return nil
}
