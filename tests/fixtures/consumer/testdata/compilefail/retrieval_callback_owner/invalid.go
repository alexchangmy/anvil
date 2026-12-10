package invalid

import (
	"anvil.test/consumer/retrievalqueries"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.RetrievalHooks[retrievalqueries.Member]{
	Retrieved: func(context.Context, database.Executor, retrievalqueries.Group) error { return nil },
}
