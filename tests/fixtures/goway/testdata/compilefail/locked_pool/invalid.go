package locked_pool

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database"
)

func F() {
	var ex database.Executor
	orm.AllLocked(context.Background(), ex, orm.Lock(models.Orders.Query()))
}
