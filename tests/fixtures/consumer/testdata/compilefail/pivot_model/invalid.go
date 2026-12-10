package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var invalid = orm.ManyToManyOf(models.Users.Groups, orm.JoinKeys(models.Users.ID, models.Memberships.UserID), orm.JoinKeys(models.Friendships.ToID, models.Users.ID))
