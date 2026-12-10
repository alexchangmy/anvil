package invalid

import (
	"anvil.test/consumer/observerqueries"
	"github.com/alexchangmy/anvil/database/orm"
)

var _, _ = orm.NewObserver[observerqueries.Record]("wrong").Declare(func() orm.Hooks[observerqueries.Plain] { return orm.Hooks[observerqueries.Plain]{} })
