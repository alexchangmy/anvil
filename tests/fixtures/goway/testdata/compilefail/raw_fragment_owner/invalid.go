package raw_fragment_owner

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = models.Users.Query().Where(orm.WhereRaw[models.Order]("true"))
