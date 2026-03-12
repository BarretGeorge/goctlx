package template

import (
	sqltemplates "goctlx/internal/generator/model/sql/templates"
)

// Vars defines a template for var block in model.
var Vars = sqltemplates.MustRead("var.tpl")

// Types defines a template for types in model.
var Types = sqltemplates.MustRead("types.tpl")

// Tag defines a tag template text.
var Tag = sqltemplates.MustRead("tag.tpl")

// TableName defines a template that generate the tableName method.
var TableName = sqltemplates.MustRead("table-name.tpl")

// New defines the template for creating model instance.
var New = sqltemplates.MustRead("model-new.tpl")

// ModelCustom defines a template for extension.
var ModelCustom = sqltemplates.MustRead("model.tpl")

// ModelGen defines a template for model.
var ModelGen = sqltemplates.MustRead("model-gen.tpl")

// Insert defines a template for insert code in model.
var Insert = sqltemplates.MustRead("insert.tpl")

// InsertMethod defines an interface method template for insert code in model.
var InsertMethod = sqltemplates.MustRead("interface-insert.tpl")

// Update defines a template for generating update codes.
var Update = sqltemplates.MustRead("update.tpl")

// UpdateMethod defines an interface method template for generating update codes.
var UpdateMethod = sqltemplates.MustRead("interface-update.tpl")

// Imports defines a import template for model in cache case.
var Imports = sqltemplates.MustRead("import.tpl")

// ImportsNoCache defines a import template for model in normal case.
var ImportsNoCache = sqltemplates.MustRead("import-no-cache.tpl")

// FindOne defines find row by id.
var FindOne = sqltemplates.MustRead("find-one.tpl")

// FindOneByField defines find row by field.
var FindOneByField = sqltemplates.MustRead("find-one-by-field.tpl")

// FindOneByFieldExtraMethod defines find row by field with extras.
var FindOneByFieldExtraMethod = sqltemplates.MustRead("find-one-by-field-extra-method.tpl")

// FindOneMethod defines find row method.
var FindOneMethod = sqltemplates.MustRead("interface-find-one.tpl")

// FindOneByFieldMethod defines find row by field method.
var FindOneByFieldMethod = sqltemplates.MustRead("interface-find-one-by-field.tpl")

// Field defines a filed template for types.
var Field = sqltemplates.MustRead("field.tpl")

// Error defines an error template.
var Error = sqltemplates.MustRead("err.tpl")

// Delete defines a delete template.
var Delete = sqltemplates.MustRead("delete.tpl")

// DeleteMethod defines a delete template for interface method.
var DeleteMethod = sqltemplates.MustRead("interface-delete.tpl")
