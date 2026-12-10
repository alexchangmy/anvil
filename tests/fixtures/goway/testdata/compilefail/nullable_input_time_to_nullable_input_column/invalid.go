package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/temporal"
)

var source orm.NullableInputTime[models.User, temporal.DateTime, temporal.DateTime]
var _ = orm.NullableInputColumn[models.User, temporal.DateTime, temporal.DateTime](source)
