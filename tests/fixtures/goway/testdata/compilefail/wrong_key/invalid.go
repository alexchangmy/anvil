package wrong_key

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/model"
)

func F() {
	var ex database.Executor
	var key model.ID[models.User]
	orm.Find(context.Background(), ex, models.Orders.Table, key)
}
