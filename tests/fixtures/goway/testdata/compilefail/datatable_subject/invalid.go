package invalid

import (
	"anvil.test/goway/reporting"
	"context"
	"github.com/alexchangmy/anvil/datatable"
)

type authority struct{ Tenant int64 }

var table datatable.Table[reporting.Member, reporting.OrderRow, authority]

func invalid(manager *datatable.Manager, actor reporting.Member) {
	_, _ = table.Query(context.Background(), manager, actor, datatable.Request{})
}
