package command

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"goctlx/internal/modelsql"
)

var (
	executeMySQLDataSource  = runLocalMySQLDataSource
	generateMySQLDataSource = modelsql.GenerateMySQLDataSource
)

type modelMySQLDataSourceOptions struct {
	URL           string
	Tables        []string
	Dir           string
	Style         string
	Home          string
	Remote        string
	Branch        string
	Cache         bool
	Idea          bool
	Strict        bool
	IgnoreColumns []string
}

func runModel(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || isCurrentLevelHelp(args) {
		printModelUsage(stdout)
		return 0
	}

	switch args[0] {
	case "mysql":
		return runModelMySQL(args[1:], stdout, stderr)
	case "mongo":
		return runModelMongo(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown model subcommand %q\n\n", args[0])
		printModelUsage(stderr)
		return 2
	}
}

func runModelMySQL(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || isCurrentLevelHelp(args) {
		printModelMySQLUsage(stdout)
		return 0
	}

	switch args[0] {
	case "datasource":
		return runModelMySQLDatasource(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown model mysql subcommand %q\n\n", args[0])
		printModelMySQLUsage(stderr)
		return 2
	}
}

func runModelMySQLDatasource(args []string, stdout, stderr io.Writer) int {
	if isHelpRequest(args) {
		printModelMySQLDatasourceUsage(stdout)
		return 0
	}

	opts, err := parseModelMySQLDatasourceOptions(args)
	if err != nil {
		fmt.Fprintf(stderr, "parse model mysql datasource options: %v\n\n", err)
		printModelMySQLDatasourceUsage(stderr)
		return 2
	}
	if err := opts.Validate(); err != nil {
		fmt.Fprintf(stderr, "invalid model mysql datasource options: %v\n\n", err)
		printModelMySQLDatasourceUsage(stderr)
		return 2
	}

	if err := executeMySQLDataSource(opts); err != nil {
		fmt.Fprintf(stderr, "generate model mysql datasource: %v\n", err)
		return 1
	}

	return 0
}

func parseModelMySQLDatasourceOptions(args []string) (modelMySQLDataSourceOptions, error) {
	opts := modelMySQLDataSourceOptions{
		IgnoreColumns: []string{
			"create_at",
			"created_at",
			"create_time",
			"update_at",
			"updated_at",
			"update_time",
		},
	}

	fs := flag.NewFlagSet("model mysql datasource", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var (
		tables        multiValueFlag
		ignoreColumns multiValueFlag
	)

	ignoreColumns = append(ignoreColumns, opts.IgnoreColumns...)

	fs.StringVar(&opts.URL, "url", "", "mysql datasource url")
	fs.Var(&tables, "table", "table or table glob")
	fs.Var(&tables, "t", "table or table glob")
	fs.BoolVar(&opts.Cache, "cache", false, "generate cache model")
	fs.BoolVar(&opts.Cache, "c", false, "generate cache model")
	fs.StringVar(&opts.Dir, "dir", "", "target dir")
	fs.StringVar(&opts.Dir, "d", "", "target dir")
	fs.StringVar(&opts.Style, "style", "", "file naming style")
	fs.BoolVar(&opts.Idea, "idea", false, "idea mode")
	fs.BoolVar(&opts.Strict, "strict", false, "strict mode")
	fs.StringVar(&opts.Home, "home", "", "template home")
	fs.StringVar(&opts.Remote, "remote", "", "template remote")
	fs.StringVar(&opts.Branch, "branch", "", "template remote branch")
	fs.Var(&ignoreColumns, "ignore-columns", "ignored columns")
	fs.Var(&ignoreColumns, "i", "ignored columns")

	if err := fs.Parse(args); err != nil {
		return opts, err
	}
	if fs.NArg() > 0 {
		return opts, fmt.Errorf("unexpected arguments: %s", strings.Join(fs.Args(), " "))
	}

	opts.Tables = append(opts.Tables, tables...)
	opts.IgnoreColumns = append([]string(nil), ignoreColumns...)

	return opts, nil
}

func (o modelMySQLDataSourceOptions) Validate() error {
	if strings.TrimSpace(o.URL) == "" {
		return errors.New("missing -url")
	}

	return nil
}

func runLocalMySQLDataSource(opts modelMySQLDataSourceOptions) error {
	return generateMySQLDataSource(modelsql.DataSourceOptions{
		URL:           strings.TrimSpace(opts.URL),
		Tables:        append([]string(nil), opts.Tables...),
		Dir:           strings.TrimSpace(opts.Dir),
		Style:         strings.TrimSpace(opts.Style),
		Home:          strings.TrimSpace(opts.Home),
		Remote:        strings.TrimSpace(opts.Remote),
		Branch:        strings.TrimSpace(opts.Branch),
		Cache:         opts.Cache,
		Idea:          opts.Idea,
		Strict:        opts.Strict,
		IgnoreColumns: append([]string(nil), opts.IgnoreColumns...),
	})
}

func isHelpRequest(args []string) bool {
	if len(args) == 0 {
		return false
	}
	if args[0] == "help" {
		return true
	}
	for _, arg := range args {
		if arg == "-h" || arg == "--help" {
			return true
		}
	}
	return false
}

func isCurrentLevelHelp(args []string) bool {
	if len(args) == 0 {
		return false
	}

	switch args[0] {
	case "help", "-h", "--help":
		return true
	default:
		return false
	}
}

func printModelUsage(w io.Writer) {
	fmt.Fprint(w, `Usage:
  goctlx model mysql datasource [flags]
  goctlx model mongo [flags]

Subcommands:
  mysql       MySQL model generation commands
  mongo       Mongo model generation commands
`)
}

func printModelMySQLUsage(w io.Writer) {
	fmt.Fprint(w, `Usage:
  goctlx model mysql datasource [flags]

Subcommands:
  datasource  Generate model code from a MySQL datasource
`)
}

func printModelMySQLDatasourceUsage(w io.Writer) {
	fmt.Fprint(w, `Generate model from datasource

Usage:
  goctlx model mysql datasource [flags]

Examples:
  goctlx model mysql datasource -url="root:pass@tcp(127.0.0.1:3306)/demo" -dir="gen" -cache=true --style=go_zero
  goctlx model mysql datasource --url="root:pass@tcp(127.0.0.1:3306)/demo" --table="user" --dir="gen" --cache --style=go_zero --home=tpl

Common flags:
  --url string             The datasource, like "root:password@tcp(127.0.0.1:3306)/database"
  -t, --table              The table or table globbing patterns in the database. Optional; defaults to all tables.
  -d, --dir string         The target dir
  -c, --cache              Generate code with cache
      --style string       The file naming format, for example go_zero
      --home string        Template home path. Optional; defaults to ~/.goctl/<goctlx-version>/model.
      --remote string      Reserved, currently unsupported in independent mode
      --branch string      Reserved, used with --remote when that is implemented
      --strict             Generate model in strict mode
  -i, --ignore-columns     Ignore columns while creating or updating rows
`)
}
