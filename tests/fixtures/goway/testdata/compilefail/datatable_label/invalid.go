package invalid

import (
	"anvil.test/goway/reporting"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/datatable"
	"github.com/alexchangmy/anvil/validation"
)

func invalid(label string) {
	_ = datatable.Column(validation.DefineBinding("name", func(r *reporting.Member) *string { return &r.Name }), label, expr.AsSelected(expr.Row(expr.Value(reporting.Members.Name))))
}
