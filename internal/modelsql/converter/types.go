package converter

import (
	"fmt"
	"strings"
)

var unsignedTypeMap = map[string]string{
	"int":   "uint",
	"int8":  "uint8",
	"int16": "uint16",
	"int32": "uint32",
	"int64": "uint64",
}

var mysqlDataTypeMap = map[string]string{
	"bit":             "byte",
	"tinyint":         "int64",
	"smallint":        "int64",
	"mediumint":       "int64",
	"int":             "int64",
	"int1":            "int64",
	"int2":            "int64",
	"int3":            "int64",
	"int4":            "int64",
	"int8":            "int64",
	"integer":         "int64",
	"bigint":          "int64",
	"float":           "float64",
	"float4":          "float64",
	"float8":          "float64",
	"double":          "float64",
	"decimal":         "float64",
	"dec":             "float64",
	"fixed":           "float64",
	"numeric":         "float64",
	"real":            "float64",
	"date":            "time.Time",
	"datetime":        "time.Time",
	"timestamp":       "time.Time",
	"time":            "string",
	"year":            "int64",
	"char":            "string",
	"varchar":         "string",
	"nvarchar":        "string",
	"nchar":           "string",
	"character":       "string",
	"longvarchar":     "string",
	"linestring":      "string",
	"multilinestring": "string",
	"binary":          "string",
	"varbinary":       "string",
	"tinytext":        "string",
	"text":            "string",
	"mediumtext":      "string",
	"longtext":        "string",
	"enum":            "string",
	"set":             "string",
	"json":            "string",
	"blob":            "string",
	"longblob":        "string",
	"mediumblob":      "string",
	"tinyblob":        "string",
	"bool":            "bool",
	"boolean":         "bool",
}

func ConvertStringDataType(dataBaseType string, isDefaultNull, unsigned, strict bool) (goType string, isPQArray bool, err error) {
	tp, ok := mysqlDataTypeMap[strings.ToLower(strings.TrimSpace(dataBaseType))]
	if !ok {
		return "", false, fmt.Errorf("unsupported database type: %s", dataBaseType)
	}

	return mayConvertNullType(tp, isDefaultNull, unsigned, strict), false, nil
}

func mayConvertNullType(goDataType string, isDefaultNull, unsigned, strict bool) string {
	if !isDefaultNull {
		if unsigned && strict {
			if ret, ok := unsignedTypeMap[goDataType]; ok {
				return ret
			}
		}
		return goDataType
	}

	switch goDataType {
	case "int64":
		return "sql.NullInt64"
	case "int32":
		return "sql.NullInt32"
	case "float64":
		return "sql.NullFloat64"
	case "bool":
		return "sql.NullBool"
	case "string":
		return "sql.NullString"
	case "time.Time":
		return "sql.NullTime"
	default:
		if unsigned {
			if ret, ok := unsignedTypeMap[goDataType]; ok {
				return ret
			}
		}
		return goDataType
	}
}
