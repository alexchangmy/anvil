package invalid

import (
	"anvil.test/consumer/reporting"
	"context"
	"github.com/alexchangmy/anvil/datatable"
)

func invalid(manager *datatable.Manager, actor reporting.Operator) {
	_, _ = reporting.Members.Query(context.Background(), manager, actor, datatable.Request{})
}
