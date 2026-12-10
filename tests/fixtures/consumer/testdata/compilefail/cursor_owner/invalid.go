package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/value"
)

var wrong orm.Cursor[models.Order]
var invalid = orm.CursorRequest[models.User]{Size: 2, After: value.Set(wrong)}
