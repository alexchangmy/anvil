package invalid

import (
	"anvil.test/consumer/inputqueries"
	"anvil.test/consumer/observerqueries"
	"github.com/alexchangmy/anvil/database/orm"
)

func invalid(write *orm.Write[inputqueries.Member]) {
	_ = orm.WriteUnset(write, func() func(arg0 string) orm.Assignment[observerqueries.Plain] {
		receiver := observerqueries.Plains.Name
		return func(arg0 string) orm.Assignment[observerqueries.Plain] { return orm.Set(receiver, arg0) }
	}())
}
