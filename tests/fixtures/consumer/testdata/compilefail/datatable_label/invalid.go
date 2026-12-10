package invalid

import (
	"anvil.test/consumer/reporting"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/datatable"
)

func invalid(label string) {
	_ = datatable.Column(reporting.MemberRowColumns().Name, label, expr.AsSelected(expr.TextRow(reporting.MemberModels.Name)))
}
