package invalid

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database/orm"
)

var _, _ = orm.LoadFrom(context.Background(), nil, orm.Lock(models.Users.Query()), []models.User{})
