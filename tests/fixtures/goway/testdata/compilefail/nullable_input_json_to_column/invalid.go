package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/value"
)

var source orm.NullableInputJSON[models.User, string, string]
var _ = orm.NullableInputColumn[models.User, string, value.JSON[string]](source)
