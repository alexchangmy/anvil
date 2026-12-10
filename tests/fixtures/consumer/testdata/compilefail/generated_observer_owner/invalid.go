package invalid

import (
	"anvil.test/consumer/observerqueries"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/foundation"
)

func invalid(r *foundation.Registrar, pool foundation.Key[*database.DB]) {
	_ = orm.RegisterObserver[observerqueries.Record](r, pool, orm.NewObserver[observerqueries.Plain]("wrong"), func(foundation.Resolver) (func() orm.Hooks[observerqueries.Record], error) {
		return func() orm.Hooks[observerqueries.Record] { return orm.Hooks[observerqueries.Record]{} }, nil
	})
}
