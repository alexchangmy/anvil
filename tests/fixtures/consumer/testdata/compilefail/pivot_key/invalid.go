package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var slot orm.Through[models.User, models.User, models.Membership]
var invalid = orm.ManyToManyOf(slot, orm.JoinKeys(models.Users.ID, models.Memberships.UserID), orm.JoinKeys(models.Memberships.GroupCode, models.Users.ID))
