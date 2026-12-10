package invalid

import (
	"anvil.test/consumer/reporting"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/datatable"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

var integerCell = datatable.ScalarCell(anvilhttp.IntegerQuery[int64]())
var invalid = datatable.Column(reporting.MemberRowColumns().Name, reporting.MemberNameLabel, expr.AsSelected(expr.TextRow(reporting.MemberModels.Name)), datatable.ExportAs(expr.AsSelected(expr.TextRow(reporting.MemberModels.Name)), integerCell))
