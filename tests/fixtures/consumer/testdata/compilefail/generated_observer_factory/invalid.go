package invalid

import (
	"anvil.test/consumer/observerqueries"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/foundation"
)

func invalid(r *foundation.Registrar, pool foundation.Key[*database.DB]) {
	_ = orm.RegisterObserver(r, pool, orm.NewObserver[observerqueries.Record]("wrong"), func(foundation.Resolver) (func() orm.Hooks[observerqueries.Plain], error) {
		return func() orm.Hooks[observerqueries.Plain] { return orm.Hooks[observerqueries.Plain]{} }, nil
	})
}
