package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var source orm.InputEnum[models.User, models.Status, models.Status]
var _ = orm.InputText[models.User, models.Status, models.Status](source)
