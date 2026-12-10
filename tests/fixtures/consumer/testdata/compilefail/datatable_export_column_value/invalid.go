package invalid

import (
	"anvil.test/consumer/reporting"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/datatable"
	"github.com/alexchangmy/anvil/decimal"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

var exportBalance = datatable.ExportAs(expr.AsSelected(expr.Row(expr.Value(reporting.MemberModels.Balance))), datatable.ScalarCell(anvilhttp.TextQuery[decimal.Decimal, *decimal.Decimal]()))
var invalid = datatable.Column(
	reporting.MemberRowColumns().Name,
	reporting.MemberNameLabel,
	expr.AsSelected(expr.TextRow(reporting.MemberModels.Name)),
	exportBalance,
)
