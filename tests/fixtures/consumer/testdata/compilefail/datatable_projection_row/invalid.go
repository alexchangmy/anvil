package invalid

import (
	"anvil.test/consumer/reporting"
	"github.com/alexchangmy/anvil/datatable"
)

var invalid = datatable.Spec[reporting.Member, reporting.MemberRow, reporting.Authority]{Row: reporting.OrderRowJSON()}
