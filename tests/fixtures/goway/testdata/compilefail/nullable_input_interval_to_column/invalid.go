package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/temporal"
)

var source orm.NullableInputInterval[models.User, string]
var _ = orm.NullableInputColumn[models.User, string, temporal.Interval](source)
