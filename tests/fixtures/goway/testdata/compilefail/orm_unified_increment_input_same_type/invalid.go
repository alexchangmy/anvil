package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var input orm.InputNumber[models.User, int64, int64]
var _ = orm.Increment(input, int64(1))
