package invalid

import (
	"anvil.test/goway/reporting"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/datatable"
)

var name = expr.TextRow(reporting.Members.Name)
var invalid = datatable.SortBy[reporting.Member, string](name)
