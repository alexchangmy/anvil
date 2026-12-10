package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var source orm.UpdateMapping[models.User, models.User]
var _ = orm.InsertMapping[models.User, models.User](source)
