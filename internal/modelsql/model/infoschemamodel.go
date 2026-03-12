package model

import (
	"database/sql"
	"fmt"
	"sort"

	modelsqlutil "goctlx/internal/modelsql/sqlutil"
)

const indexPri = "PRIMARY"

type (
	InformationSchemaModel struct {
		db *sql.DB
	}

	Column struct {
		*DbColumn
		Index *DbIndex
	}

	DbColumn struct {
		Name            string
		DataType        string
		ColumnType      string
		Extra           string
		Comment         string
		ColumnDefault   any
		IsNullAble      string
		OrdinalPosition int
	}

	DbIndex struct {
		ColumnName string
		IndexName  string
		NonUnique  int
		SeqInIndex int
	}

	ColumnData struct {
		Db      string
		Table   string
		Columns []*Column
	}

	Table struct {
		Db          string
		Table       string
		Columns     []*Column
		UniqueIndex map[string][]*Column
		PrimaryKey  *Column
		NormalIndex map[string][]*Column
	}
)

func NewInformationSchemaModel(db *sql.DB) *InformationSchemaModel {
	return &InformationSchemaModel{db: db}
}

func (m *InformationSchemaModel) GetAllTables(database string) ([]string, error) {
	rows, err := m.db.Query(`select TABLE_NAME from TABLES where TABLE_SCHEMA = ?`, database)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err != nil {
			return nil, err
		}
		tables = append(tables, table)
	}

	return tables, rows.Err()
}

func (m *InformationSchemaModel) FindColumns(dbName, table string) (*ColumnData, error) {
	rows, err := m.db.Query(`SELECT c.COLUMN_NAME,c.DATA_TYPE,c.COLUMN_TYPE,EXTRA,c.COLUMN_COMMENT,c.COLUMN_DEFAULT,c.IS_NULLABLE,c.ORDINAL_POSITION from COLUMNS c WHERE c.TABLE_SCHEMA = ? and c.TABLE_NAME = ?`, dbName, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	indexes, err := m.findIndexes(dbName, table)
	if err != nil {
		return nil, err
	}

	var list []*Column
	for rows.Next() {
		var (
			item          DbColumn
			columnDefault sql.NullString
		)
		if err := rows.Scan(
			&item.Name,
			&item.DataType,
			&item.ColumnType,
			&item.Extra,
			&item.Comment,
			&columnDefault,
			&item.IsNullAble,
			&item.OrdinalPosition,
		); err != nil {
			return nil, err
		}
		if columnDefault.Valid {
			item.ColumnDefault = columnDefault.String
		}

		item.Comment = modelsqlutil.TrimNewLine(item.Comment)
		columnIndexes := indexes[item.Name]
		if len(columnIndexes) == 0 {
			list = append(list, &Column{DbColumn: &item})
			continue
		}
		for _, index := range columnIndexes {
			copyItem := item
			list = append(list, &Column{
				DbColumn: &copyItem,
				Index:    index,
			})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	sort.Slice(list, func(i, j int) bool {
		return list[i].OrdinalPosition < list[j].OrdinalPosition
	})

	return &ColumnData{
		Db:      dbName,
		Table:   table,
		Columns: list,
	}, nil
}

func (m *InformationSchemaModel) findIndexes(dbName, table string) (map[string][]*DbIndex, error) {
	rows, err := m.db.Query(`SELECT s.COLUMN_NAME,s.INDEX_NAME,s.NON_UNIQUE,s.SEQ_IN_INDEX from STATISTICS s WHERE s.TABLE_SCHEMA = ? and s.TABLE_NAME = ?`, dbName, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	indexes := make(map[string][]*DbIndex)
	for rows.Next() {
		var item DbIndex
		if err := rows.Scan(&item.ColumnName, &item.IndexName, &item.NonUnique, &item.SeqInIndex); err != nil {
			return nil, err
		}
		copyItem := item
		indexes[item.ColumnName] = append(indexes[item.ColumnName], &copyItem)
	}

	return indexes, rows.Err()
}

func (c *ColumnData) Convert() (*Table, error) {
	table := &Table{
		Db:          c.Db,
		Table:       c.Table,
		Columns:     c.Columns,
		UniqueIndex: map[string][]*Column{},
		NormalIndex: map[string][]*Column{},
	}

	indexMap := make(map[string][]*Column)
	for _, column := range c.Columns {
		if column.Index != nil {
			indexMap[column.Index.IndexName] = append(indexMap[column.Index.IndexName], column)
		}
	}

	primaryColumns := indexMap[indexPri]
	if len(primaryColumns) == 0 {
		return nil, fmt.Errorf("db:%s, table:%s, missing primary key", c.Db, c.Table)
	}
	if len(primaryColumns) > 1 {
		return nil, fmt.Errorf("db:%s, table:%s, joint primary key is not supported", c.Db, c.Table)
	}

	table.PrimaryKey = primaryColumns[0]
	for indexName, columns := range indexMap {
		if indexName == indexPri {
			continue
		}

		if columns[0].Index != nil && columns[0].Index.NonUnique == 0 {
			table.UniqueIndex[indexName] = columns
			continue
		}
		table.NormalIndex[indexName] = columns
	}

	return table, nil
}
