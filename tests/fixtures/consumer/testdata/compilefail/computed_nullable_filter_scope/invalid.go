package invalid

import (
	"anvil.test/consumer/jsonqueries"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/datatable"
)

var _ datatable.RowNullable[jsonqueries.Policy, bool] = expr.NullableCompareFilter(expr.JSONContainsNullable(expr.Value(jsonqueries.Documents.Backup), expr.Value(jsonqueries.Documents.Backup)))
