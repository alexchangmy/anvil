package invalid

import (
	"anvil.test/consumer/reporting"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/datatable"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

var filterName = datatable.FilterBy(datatable.Where(anvilhttp.StringQuery[string](), expr.TextFilter(expr.TextRow(reporting.MemberModels.Name))))
var invalid = datatable.Column(reporting.MemberRowColumns().Nickname, reporting.NicknameLabel, expr.AsSelected(expr.TextNullableRow(reporting.MemberModels.Nickname)), filterName)
