package command

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	modelmongo "goctlx/internal/generator/model/mongo"
)

var (
	executeMongoModel  = runLocalMongoModel
	generateMongoModel = modelmongo.Generate
)

type modelMongoOptions struct {
	Types  []string
	Dir    string
	Style  string
	Home   string
	Remote string
	Branch string
	Cache  bool
	Easy   bool
}

func runModelMongo(args []string, stdout, stderr io.Writer) int {
	if isHelpRequest(args) {
		printModelMongoUsage(stdout)
		return 0
	}

	opts, err := parseModelMongoOptions(args)
	if err != nil {
		fmt.Fprintf(stderr, "parse model mongo options: %v\n\n", err)
		printModelMongoUsage(stderr)
		return 2
	}
	if err := opts.Validate(); err != nil {
		fmt.Fprintf(stderr, "invalid model mongo options: %v\n\n", err)
		printModelMongoUsage(stderr)
		return 2
	}

	if err := executeMongoModel(opts); err != nil {
		fmt.Fprintf(stderr, "generate model mongo: %v\n", err)
		return 1
	}

	return 0
}

func parseModelMongoOptions(args []string) (modelMongoOptions, error) {
	var opts modelMongoOptions

	fs := flag.NewFlagSet("model mongo", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var types multiValueFlag
	fs.Var(&types, "type", "specified model type name")
	fs.Var(&types, "t", "specified model type name")
	fs.BoolVar(&opts.Cache, "cache", false, "generate cache model")
	fs.BoolVar(&opts.Cache, "c", false, "generate cache model")
	fs.BoolVar(&opts.Easy, "easy", false, "generate code with auto generated CollectionName")
	fs.BoolVar(&opts.Easy, "e", false, "generate code with auto generated CollectionName")
	fs.StringVar(&opts.Dir, "dir", "", "target dir")
	fs.StringVar(&opts.Dir, "d", "", "target dir")
	fs.StringVar(&opts.Style, "style", "", "file naming style")
	fs.StringVar(&opts.Home, "home", "", "template home")
	fs.StringVar(&opts.Remote, "remote", "", "template remote")
	fs.StringVar(&opts.Branch, "branch", "", "template remote branch")

	if err := fs.Parse(args); err != nil {
		return opts, err
	}
	if fs.NArg() > 0 {
		return opts, fmt.Errorf("unexpected arguments: %s", strings.Join(fs.Args(), " "))
	}

	opts.Types = append(opts.Types, types...)
	return opts, nil
}

func (o modelMongoOptions) Validate() error {
	for _, item := range o.Types {
		if strings.TrimSpace(item) != "" {
			return nil
		}
	}

	return errors.New("missing -type")
}

func runLocalMongoModel(opts modelMongoOptions) error {
	return generateMongoModel(modelmongo.Options{
		Types:  append([]string(nil), opts.Types...),
		Dir:    strings.TrimSpace(opts.Dir),
		Style:  strings.TrimSpace(opts.Style),
		Home:   strings.TrimSpace(opts.Home),
		Remote: strings.TrimSpace(opts.Remote),
		Branch: strings.TrimSpace(opts.Branch),
		Cache:  opts.Cache,
		Easy:   opts.Easy,
	})
}

func printModelMongoUsage(w io.Writer) {
	fmt.Fprint(w, `Generate mongo model

Usage:
  goctlx model mongo [flags]

Examples:
  goctlx model mongo -type=User -dir=model --style=go_zero
  goctlx model mongo --type=User,Profile --dir=model --cache --easy --home=tpl

Common flags:
  -t, --type strings      Specified model type name
  -d, --dir string        The target dir
  -c, --cache             Generate code with cache
  -e, --easy              Generate code with auto generated CollectionName for easy declare
      --style string      The file naming format, for example go_zero
      --home string       Template home path. Optional; defaults to ~/.goctl/<goctlx-version>/mongo.
      --remote string     Reserved, currently unsupported in independent mode
      --branch string     Reserved, used with --remote when that is implemented
`)
}
