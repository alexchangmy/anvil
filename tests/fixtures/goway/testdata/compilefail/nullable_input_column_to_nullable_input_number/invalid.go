package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var source orm.NullableInputColumn[models.User, int, int]
var _ = orm.NullableInputNumber[models.User, int, int](source)
