package invalid

import (
	"anvil.test/goway/reporting"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/datatable"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

var invalid = datatable.Where[reporting.Member, string](anvilhttp.StringQuery[string](), expr.OrderRow(expr.Value(reporting.Members.Balance)))
