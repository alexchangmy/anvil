package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/consumer/models"
	"context"
)

var invalid, _ = orm.Find(context.Background(), nil, models.Countries.Table, models.StatusActive)
