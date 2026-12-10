package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/value"
)

var source orm.InputJSON[models.User, string, string]
var _ = orm.InputColumn[models.User, string, value.JSON[string]](source)
