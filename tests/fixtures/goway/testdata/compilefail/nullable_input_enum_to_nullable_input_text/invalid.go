package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var source orm.NullableInputEnum[models.User, models.Status, models.Status]
var _ = orm.NullableInputText[models.User, models.Status, models.Status](source)
