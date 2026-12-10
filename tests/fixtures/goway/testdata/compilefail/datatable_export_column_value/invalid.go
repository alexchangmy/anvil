package invalid

import (
	"anvil.test/goway/reporting"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/datatable"
	"github.com/alexchangmy/anvil/decimal"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/validation"
)

var balance = expr.AsSelected(expr.Row(expr.Value(reporting.Members.Balance)))
var option = datatable.ExportAs(balance, datatable.ScalarCell(anvilhttp.TextQuery[decimal.Decimal, *decimal.Decimal]()))
var invalid = datatable.Column(
	validation.DefineBinding("name", func(r *reporting.Member) *string { return &r.Name }),
	"reports.name",
	expr.AsSelected(expr.Row(expr.Value(reporting.Members.Name))),
	option,
)
