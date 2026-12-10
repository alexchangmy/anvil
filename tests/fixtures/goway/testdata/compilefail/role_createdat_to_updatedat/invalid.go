package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/temporal"
)

var source orm.CreatedAt[models.User, temporal.DateTime]
var _ = orm.UpdatedAt[models.User, temporal.DateTime](source)
