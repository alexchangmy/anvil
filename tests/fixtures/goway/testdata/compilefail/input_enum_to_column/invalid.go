package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var source orm.InputEnum[models.User, models.Level, models.Level]
var _ = orm.InputColumn[models.User, models.Level, models.Level](source)
