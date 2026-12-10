package invalid

import (
	"anvil.test/consumer/jsonqueries"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/datatable"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

var _ = datatable.Where(anvilhttp.StringQuery[string](), expr.CompareFilter(expr.JSONContains(expr.Value(jsonqueries.Documents.Settings), expr.Value(jsonqueries.Documents.Settings))))
