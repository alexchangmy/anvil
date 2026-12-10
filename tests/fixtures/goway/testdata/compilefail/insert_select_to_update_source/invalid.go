package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var source orm.InsertSelect[models.User, models.User]
var _ = orm.UpdateSource[models.User, models.User](source)
