package invalid

import (
	"anvil.test/goway/reporting"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/datatable"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/validation"
)

var option = datatable.FilterBy(datatable.Where(anvilhttp.StringQuery[string](), expr.TextFilter(expr.TextRow(reporting.Orders.Label))))
var invalid = datatable.Column(
	validation.DefineBinding("name", func(r *reporting.Member) *string { return &r.Name }),
	"reports.name",
	expr.AsSelected(expr.Row(expr.Value(reporting.Members.Name))),
	option,
)
