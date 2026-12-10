package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.DeleteUsing(models.Users.Query(), rows.From(models.Users.Query())).Values(orm.Set(models.Users.Age, 1))
