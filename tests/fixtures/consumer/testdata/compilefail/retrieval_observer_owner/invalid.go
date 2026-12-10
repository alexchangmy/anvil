package invalid

import (
	"anvil.test/consumer/retrievalqueries"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/foundation"
)

func wrongOwner(r *foundation.Registrar, pool foundation.Key[*database.DB]) {
	_ = orm.RegisterRetrievalObserver[retrievalqueries.Member](r, pool, orm.NewRetrievalObserver[retrievalqueries.Group]("wrong"), func(foundation.Resolver) (func() orm.RetrievalHooks[retrievalqueries.Member], error) {
		return func() orm.RetrievalHooks[retrievalqueries.Member] {
			return orm.RetrievalHooks[retrievalqueries.Member]{}
		}, nil
	})
}
