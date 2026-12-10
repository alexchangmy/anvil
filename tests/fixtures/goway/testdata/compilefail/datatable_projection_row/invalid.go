package invalid

import (
	"anvil.test/goway/reporting"
	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/datatable"
)

var invalid = datatable.Spec[reporting.Member, reporting.Member, struct{}]{Row: contract.DefineJSON[reporting.OrderRow](contract.Schema{})}
