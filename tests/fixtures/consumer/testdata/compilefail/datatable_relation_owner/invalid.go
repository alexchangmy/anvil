package invalid

import (
	"anvil.test/consumer/reporting"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/datatable"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

var invalid = datatable.Related[reporting.Member, reporting.Order, string](datatable.Where(anvilhttp.StringQuery[string](), expr.TextFilter(expr.TextRow(reporting.OrderModels.Label))), func(p expr.Predicate[reporting.Member]) expr.Predicate[reporting.Member] { return p })
