package parser

import (
	"errors"
	"sort"
	"strings"

	"goctlx/internal/modelsql/converter"
	"goctlx/internal/modelsql/model"
	"goctlx/internal/modelsql/util/console"
	"goctlx/internal/modelsql/util/stringx"
)

const timeImport = "time.Time"

type (
	Table struct {
		Name        stringx.String
		Db          stringx.String
		PrimaryKey  Primary
		UniqueIndex map[string][]*Field
		Fields      []*Field
		ContainsPQ  bool
	}

	Primary struct {
		Field
		AutoIncrement bool
	}

	Field struct {
		NameOriginal    string
		Name            stringx.String
		DataType        string
		Comment         string
		SeqInIndex      int
		OrdinalPosition int
		ContainsPQ      bool
	}
)

func Parse(filename, database string, strict bool) ([]*Table, error) {
	return nil, errors.New("ddl parsing is not implemented in goctlx independent mysql generator")
}

func (t *Table) ContainsTime() bool {
	for _, item := range t.Fields {
		if item.DataType == timeImport {
			return true
		}
	}
	return false
}

func ConvertDataType(table *model.Table, strict bool) (*Table, error) {
	isPrimaryDefaultNull := table.PrimaryKey.ColumnDefault == nil && table.PrimaryKey.IsNullAble == "YES"
	isPrimaryUnsigned := strings.Contains(strings.ToLower(table.PrimaryKey.DbColumn.ColumnType), "unsigned")
	primaryDataType, containsPQ, err := converter.ConvertStringDataType(table.PrimaryKey.DataType, isPrimaryDefaultNull, isPrimaryUnsigned, strict)
	if err != nil {
		return nil, err
	}

	reply := &Table{
		ContainsPQ:  containsPQ,
		UniqueIndex: map[string][]*Field{},
		Name:        stringx.From(table.Table),
		Db:          stringx.From(table.Db),
	}

	seqInIndex := 0
	if table.PrimaryKey.Index != nil {
		seqInIndex = table.PrimaryKey.Index.SeqInIndex
	}

	reply.PrimaryKey = Primary{
		Field: Field{
			Name:            stringx.From(table.PrimaryKey.Name),
			DataType:        primaryDataType,
			Comment:         table.PrimaryKey.Comment,
			SeqInIndex:      seqInIndex,
			OrdinalPosition: table.PrimaryKey.OrdinalPosition,
		},
		AutoIncrement: strings.Contains(strings.ToLower(table.PrimaryKey.Extra), "auto_increment"),
	}

	fieldMap, err := getTableFields(table, strict)
	if err != nil {
		return nil, err
	}

	for _, field := range fieldMap {
		if field.ContainsPQ {
			reply.ContainsPQ = true
		}
		reply.Fields = append(reply.Fields, field)
	}
	sort.Slice(reply.Fields, func(i, j int) bool {
		return reply.Fields[i].OrdinalPosition < reply.Fields[j].OrdinalPosition
	})

	seenUnique := map[string]struct{}{}
	log := console.NewColorConsole()
	for indexName, each := range table.UniqueIndex {
		sort.Slice(each, func(i, j int) bool {
			if each[i].Index != nil && each[j].Index != nil {
				return each[i].Index.SeqInIndex < each[j].Index.SeqInIndex
			}
			return false
		})

		if len(each) == 1 && each[0].Name == table.PrimaryKey.Name {
			log.Warning("[ConvertDataType]: table %q, duplicate unique index with primary key: %q", table.Table, each[0].Name)
			continue
		}

		var (
			fields     []*Field
			uniqueJoin []string
		)
		for _, column := range each {
			fields = append(fields, fieldMap[column.Name])
			uniqueJoin = append(uniqueJoin, column.Name)
		}

		uniqueKey := strings.Join(uniqueJoin, ",")
		if _, ok := seenUnique[uniqueKey]; ok {
			log.Warning("[ConvertDataType]: table %q, duplicate unique index %q", table.Table, uniqueKey)
			continue
		}

		seenUnique[uniqueKey] = struct{}{}
		reply.UniqueIndex[indexName] = fields
	}

	return reply, nil
}

func getTableFields(table *model.Table, strict bool) (map[string]*Field, error) {
	fieldMap := make(map[string]*Field)
	for _, column := range table.Columns {
		isDefaultNull := column.ColumnDefault == nil && column.IsNullAble == "YES"
		isUnsigned := strings.Contains(strings.ToLower(column.ColumnType), "unsigned")
		dataType, containsPQ, err := converter.ConvertStringDataType(column.DataType, isDefaultNull, isUnsigned, strict)
		if err != nil {
			return nil, err
		}

		seqInIndex := 0
		if column.Index != nil {
			seqInIndex = column.Index.SeqInIndex
		}

		fieldMap[column.Name] = &Field{
			NameOriginal:    column.Name,
			Name:            stringx.From(column.Name),
			DataType:        dataType,
			Comment:         column.Comment,
			SeqInIndex:      seqInIndex,
			OrdinalPosition: column.OrdinalPosition,
			ContainsPQ:      containsPQ,
		}
	}

	return fieldMap, nil
}
