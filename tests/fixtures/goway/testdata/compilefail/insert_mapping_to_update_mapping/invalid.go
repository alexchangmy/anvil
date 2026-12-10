package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var source orm.InsertMapping[models.User, models.User]
var _ = orm.UpdateMapping[models.User, models.User](source)
