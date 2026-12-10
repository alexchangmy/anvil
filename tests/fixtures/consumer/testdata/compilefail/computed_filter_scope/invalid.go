package invalid

import (
	"anvil.test/consumer/jsonqueries"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/datatable"
)

var _ datatable.RowEquality[jsonqueries.Policy, bool] = expr.CompareFilter(expr.JSONContains(expr.Value(jsonqueries.Documents.Settings), expr.Value(jsonqueries.Documents.Settings)))
