package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var source orm.NullableInputNumber[models.User, models.Level, models.Level]
var _ = orm.NullableInputEnum[models.User, models.Level, models.Level](source)
