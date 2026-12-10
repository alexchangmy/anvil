package invalid

import (
	"anvil.test/consumer/reporting"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/datatable"
)

var name = expr.TextRow(reporting.MemberModels.Name)
var invalid = datatable.SortBy[reporting.Member, string](name)
