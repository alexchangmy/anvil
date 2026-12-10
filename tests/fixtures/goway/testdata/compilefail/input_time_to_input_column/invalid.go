package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/temporal"
)

var source orm.InputTime[models.User, temporal.DateTime, temporal.DateTime]
var _ = orm.InputColumn[models.User, temporal.DateTime, temporal.DateTime](source)
