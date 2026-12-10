package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var source orm.NullableInputColumn[models.User, models.Level, models.Level]
var _ = orm.NullableInputEnum[models.User, models.Level, models.Level](source)
