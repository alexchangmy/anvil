package invalid

import (
	"anvil.test/goway/reporting"
	"github.com/alexchangmy/anvil/datatable"
)

func invalid(id string) { _ = datatable.Spec[reporting.Member, reporting.OrderRow, struct{}]{ID: id} }
