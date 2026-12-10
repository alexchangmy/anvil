package invalid

import (
	"anvil.test/consumer/retrievalqueries"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/foundation"
)

func wrongFactory(r *foundation.Registrar, pool foundation.Key[*database.DB]) {
	_ = orm.RegisterRetrievalObserver[retrievalqueries.Member](r, pool, orm.NewRetrievalObserver[retrievalqueries.Member]("wrong"), func(foundation.Resolver) (func() orm.RetrievalHooks[retrievalqueries.Group], error) {
		return func() orm.RetrievalHooks[retrievalqueries.Group] { return orm.RetrievalHooks[retrievalqueries.Group]{} }, nil
	})
}
