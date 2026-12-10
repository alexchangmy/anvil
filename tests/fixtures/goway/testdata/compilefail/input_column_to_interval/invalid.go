package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/temporal"
)

var source orm.InputColumn[models.User, string, temporal.Interval]
var _ = orm.InputInterval[models.User, string](source)
