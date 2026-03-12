package modelsql

import (
	"database/sql"
	"errors"
	"path/filepath"
	"strings"

	"github.com/go-sql-driver/mysql"

	"goctlx/internal/modelsql/config"
	"goctlx/internal/modelsql/gen"
	"goctlx/internal/modelsql/model"
	"goctlx/internal/modelsql/util/console"
	"goctlx/internal/modelsql/util/pathx"
)

type DataSourceOptions struct {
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

func GenerateMySQLDataSource(opts DataSourceOptions) error {
	pathx.RegisterGoctlHome(strings.TrimSpace(opts.Home))

	if strings.TrimSpace(opts.Remote) != "" {
		return errors.New("--remote is not supported in goctlx independent mysql generator; use --home")
	}

	cfg, err := config.NewConfig(opts.Style)
	if err != nil {
		return err
	}

	infoDB, dbName, err := openInformationSchemaDB(opts.URL)
	if err != nil {
		return err
	}
	defer infoDB.Close()

	log := console.NewConsole(opts.Idea)
	im := model.NewInformationSchemaModel(infoDB)
	tables, err := im.GetAllTables(dbName)
	if err != nil {
		return err
	}

	patterns := parseTablePatterns(opts.Tables)
	matchTables := make(map[string]*model.Table)
	for _, tableName := range tables {
		if !patterns.Match(tableName) {
			continue
		}

		columnData, err := im.FindColumns(dbName, tableName)
		if err != nil {
			return err
		}
		table, err := columnData.Convert()
		if err != nil {
			return err
		}
		matchTables[tableName] = table
	}

	if len(matchTables) == 0 {
		return errors.New("no tables matched")
	}

	generator, err := gen.NewDefaultGenerator(opts.Dir, cfg,
		gen.WithConsoleOption(log),
		gen.WithIgnoreColumns(normalizeColumns(opts.IgnoreColumns)),
	)
	if err != nil {
		return err
	}

	return generator.StartFromInformationSchema(matchTables, opts.Cache, opts.Strict)
}

func openInformationSchemaDB(dsn string) (*sql.DB, string, error) {
	cfg, err := mysql.ParseDSN(strings.TrimSpace(dsn))
	if err != nil {
		return nil, "", err
	}
	if strings.TrimSpace(cfg.DBName) == "" {
		return nil, "", errors.New("missing database name in mysql dsn")
	}

	dbName := cfg.DBName
	cfg.DBName = "information_schema"

	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return nil, "", err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, "", err
	}

	return db, dbName, nil
}

type tablePatterns map[string]struct{}

func parseTablePatterns(values []string) tablePatterns {
	patterns := make(tablePatterns)
	for _, value := range values {
		for _, field := range strings.FieldsFunc(value, func(r rune) bool { return r == ',' }) {
			field = strings.TrimSpace(field)
			if field != "" {
				patterns[field] = struct{}{}
			}
		}
	}
	return patterns
}

func (p tablePatterns) Match(table string) bool {
	if len(p) == 0 {
		return true
	}

	for pattern := range p {
		matched, err := filepath.Match(pattern, table)
		if err == nil && matched {
			return true
		}
	}
	return false
}

func normalizeColumns(columns []string) []string {
	set := map[string]struct{}{}
	for _, value := range columns {
		for _, field := range strings.FieldsFunc(value, func(r rune) bool { return r == ',' }) {
			field = strings.TrimSpace(field)
			if field != "" {
				set[field] = struct{}{}
			}
		}
	}

	out := make([]string, 0, len(set))
	for value := range set {
		out = append(out, value)
	}
	return out
}
