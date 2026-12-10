package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var source orm.UpdateSource[models.User, models.User]
var _ = orm.DeleteSource[models.User, models.User](source)
