package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/temporal"
)

var source orm.InputInterval[models.User, string]
var _ = orm.InputColumn[models.User, string, temporal.Interval](source)
