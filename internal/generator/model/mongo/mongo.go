package mongo

import (
	"errors"
	"path/filepath"
	"strings"

	versioninfo "goctlx/internal"
	"goctlx/internal/modelsql/config"
	"goctlx/internal/modelsql/util"
	"goctlx/internal/modelsql/util/format"
	"goctlx/internal/modelsql/util/pathx"
	"goctlx/internal/modelsql/util/stringx"
)

type Options struct {
	Types  []string
	Dir    string
	Style  string
	Home   string
	Remote string
	Branch string
	Cache  bool
	Easy   bool
}

type context struct {
	Types  []string
	Output string
	Cache  bool
	Easy   bool
	Cfg    *config.Config
}

func Generate(opts Options) error {
	pathx.RegisterGoctlHome(strings.TrimSpace(opts.Home))

	if strings.TrimSpace(opts.Remote) != "" {
		return errors.New("--remote is not supported in goctlx independent mongo generator; use --home")
	}

	types := normalizeTypes(opts.Types)
	if len(types) == 0 {
		return errors.New("missing -type")
	}

	cfg, err := config.NewConfig(strings.TrimSpace(opts.Style))
	if err != nil {
		return err
	}

	output, err := filepath.Abs(strings.TrimSpace(opts.Dir))
	if err != nil {
		return err
	}
	if err := pathx.MkdirIfNotExist(output); err != nil {
		return err
	}

	ctx := &context{
		Types:  types,
		Output: output,
		Cache:  opts.Cache,
		Easy:   opts.Easy,
		Cfg:    cfg,
	}

	return do(ctx)
}

func do(ctx *context) error {
	if ctx.Cfg == nil {
		return errors.New("missing config")
	}

	if err := generateTypes(ctx); err != nil {
		return err
	}
	if err := generateModel(ctx); err != nil {
		return err
	}
	if err := generateCustomModel(ctx); err != nil {
		return err
	}

	return generateError(ctx)
}

func generateTypes(ctx *context) error {
	text, err := LoadTemplate(typesTemplateFile)
	if err != nil {
		return err
	}

	for _, name := range ctx.Types {
		filename, err := format.FileNamingFormat(ctx.Cfg.NamingFormat, name+"_types")
		if err != nil {
			return err
		}

		output := filepath.Join(ctx.Output, filename+".go")
		if err := util.With("mongo-types").Parse(text).GoFmt(true).SaveTo(templateData(name, ctx), output, false); err != nil {
			return err
		}
	}

	return nil
}

func generateModel(ctx *context) error {
	text, err := LoadTemplate(modelTemplateFile)
	if err != nil {
		return err
	}

	for _, name := range ctx.Types {
		filename, err := format.FileNamingFormat(ctx.Cfg.NamingFormat, name+"_model_gen")
		if err != nil {
			return err
		}

		output := filepath.Join(ctx.Output, filename+".go")
		if err := util.With("mongo-model").Parse(text).GoFmt(true).SaveTo(templateData(name, ctx), output, true); err != nil {
			return err
		}
	}

	return nil
}

func generateCustomModel(ctx *context) error {
	text, err := LoadTemplate(modelCustomTemplateFile)
	if err != nil {
		return err
	}

	for _, name := range ctx.Types {
		filename, err := format.FileNamingFormat(ctx.Cfg.NamingFormat, name+"_model")
		if err != nil {
			return err
		}

		output := filepath.Join(ctx.Output, filename+".go")
		if err := util.With("mongo-custom-model").Parse(text).GoFmt(true).SaveTo(templateData(name, ctx), output, false); err != nil {
			return err
		}
	}

	return nil
}

func generateError(ctx *context) error {
	text, err := LoadTemplate(errorTemplateFile)
	if err != nil {
		return err
	}

	output := filepath.Join(ctx.Output, "error.go")
	return util.With("mongo-error").Parse(text).GoFmt(true).SaveTo(templateData("", ctx), output, false)
}

func templateData(name string, ctx *context) map[string]any {
	return map[string]any{
		"Type":      stringx.From(name).Title(),
		"lowerType": stringx.From(name).Untitle(),
		"snakeType": stringx.From(name).ToSnake(),
		"Cache":     ctx.Cache,
		"Easy":      ctx.Easy,
		"version":   versioninfo.Version,
	}
}

func normalizeTypes(values []string) []string {
	seen := make(map[string]struct{})
	out := make([]string, 0, len(values))

	for _, value := range values {
		for _, item := range strings.Split(value, ",") {
			item = strings.TrimSpace(item)
			if item == "" {
				continue
			}
			if _, ok := seen[item]; ok {
				continue
			}
			seen[item] = struct{}{}
			out = append(out, item)
		}
	}

	return out
}
