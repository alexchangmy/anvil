package invalid

import (
	"anvil.test/consumer/reporting"
	"github.com/alexchangmy/anvil/datatable"
)

func invalid(id string) {
	_ = datatable.Spec[reporting.Member, reporting.MemberRow, reporting.Authority]{ID: id}
}
