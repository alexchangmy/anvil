package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/temporal"
)

var created orm.CreatedAt[models.User, temporal.DateTime]
var _ orm.Time[models.User, temporal.DateTime] = orm.Time[models.User, temporal.DateTime](created)
