package invalid

import (
	"anvil.test/consumer/reporting"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/datatable"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

var invalid = datatable.Where[reporting.Member, string](anvilhttp.StringQuery[string](), expr.OrderFilter(expr.OrderRow(expr.Value(reporting.MemberModels.Balance))))
