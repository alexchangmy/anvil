package invalid

import (
	"anvil.test/consumer/softqueries"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.Hooks[softqueries.Member]{Restoring: func(context.Context, *database.Tx, softqueries.Membership) error { return nil }}
