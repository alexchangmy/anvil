package invalid

import (
	"anvil.test/goway/models/jsonpaths"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/datatable"
)

type Other struct{}

var _ datatable.RowNullable[Other, bool] = expr.NullableCompareFilter(expr.JSONContainsNullable(expr.Value(jsonpaths.Documents.Backup), expr.Value(jsonpaths.Documents.Backup)))
