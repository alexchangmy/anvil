package invalid

import (
	"anvil.test/goway/models/jsonpaths"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/datatable"
)

type Other struct{}

var _ datatable.RowEquality[Other, bool] = expr.CompareFilter(expr.JSONContains(expr.Value(jsonpaths.Documents.Settings), expr.Value(jsonpaths.Documents.Settings)))
