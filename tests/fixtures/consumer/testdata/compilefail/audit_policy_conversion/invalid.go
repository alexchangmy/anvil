package invalid

import (
	"anvil.test/consumer/observerqueries"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.AuditPolicy[observerqueries.Plain](orm.AuditPolicy[observerqueries.Record]{})
