package invalid

import (
	"anvil.test/goway/reporting"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/datatable"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

var option = datatable.FilterBy(datatable.Where(anvilhttp.StringQuery[string](), expr.TextFilter(expr.TextRow(reporting.Members.Name))))
var invalid = datatable.Column(validation.DefineBinding("nickname", func(r *reporting.Member) *value.Nullable[string] { return &r.Nickname }), "reports.nickname", expr.AsSelected(expr.Row(expr.Value(reporting.Members.Nickname))), option)
