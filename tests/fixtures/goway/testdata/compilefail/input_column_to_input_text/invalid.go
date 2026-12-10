package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var source orm.InputColumn[models.User, string, string]
var _ = orm.InputText[models.User, string, string](source)
