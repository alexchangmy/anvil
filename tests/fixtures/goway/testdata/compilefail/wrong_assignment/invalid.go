package wrong_assignment

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database"
)

func F() {
	var tx database.Transactor
	orm.Insert(context.Background(), tx, models.Orders.Table, orm.Set(models.Users.Email, "x"))
}
