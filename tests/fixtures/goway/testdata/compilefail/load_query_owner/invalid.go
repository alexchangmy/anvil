package invalid

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database/orm"
)

var _, _ = orm.LoadFrom(context.Background(), nil, models.Users.Query(), []models.Order{})
var _, _ = orm.LoadMissingFrom(context.Background(), nil, models.Users.Query(), []models.Order{})
