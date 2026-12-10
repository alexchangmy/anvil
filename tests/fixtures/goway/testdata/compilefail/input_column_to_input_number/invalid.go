package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var source orm.InputColumn[models.User, int, int]
var _ = orm.InputNumber[models.User, int, int](source)
