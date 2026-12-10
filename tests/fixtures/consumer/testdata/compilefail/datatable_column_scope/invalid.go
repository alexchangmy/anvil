package invalid

import (
	"anvil.test/consumer/reporting"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/datatable"
)

var sortMember = datatable.SortBy(expr.AsSelected(expr.Row(expr.Value(reporting.MemberModels.Name))))
var invalid = datatable.Column(reporting.MemberRowColumns().Name, reporting.MemberNameLabel, expr.AsSelected(expr.TextRow(reporting.OrderModels.Label)), sortMember)
