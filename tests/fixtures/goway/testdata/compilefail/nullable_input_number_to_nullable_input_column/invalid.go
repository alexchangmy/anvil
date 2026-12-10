package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var source orm.NullableInputNumber[models.User, int, int]
var _ = orm.NullableInputColumn[models.User, int, int](source)
