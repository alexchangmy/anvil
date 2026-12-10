package invalid

import (
	"anvil.test/consumer/hookqueries"
	"anvil.test/consumer/mutatorqueries"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.Hooks[hookqueries.Member]{Updated: func(context.Context, *database.Tx, orm.Changes[mutatorqueries.Member]) error { return nil }}
