package invalid

import (
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/model"
)

var orderID model.ID[models.Order]
var invalid, _ = orm.Keyed(models.Users.Query().Where(orm.Gt(models.Users.Age, 18)), models.Users.Key()).Find(context.Background(), nil, orderID)
