package invalid

import (
	"anvil.test/goway/reporting"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/datatable"
	"github.com/alexchangmy/anvil/validation"
)

var column = datatable.Column(validation.DefineBinding("state", func(r *reporting.Member) *reporting.State { return &r.State }), "reports.state", expr.AsSelected(expr.CompareRow(expr.Value(reporting.Members.State))), datatable.SortBy(expr.AsSelected(expr.CompareRow(expr.Value(reporting.Members.State)))))
var invalid datatable.ColumnRegistration[reporting.Order, reporting.Member] = column
