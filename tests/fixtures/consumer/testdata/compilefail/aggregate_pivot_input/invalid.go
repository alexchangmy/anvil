package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var invalid = expr.Related(orm.Pivot(models.UserLinks.Groups), expr.CountDistinctField(models.Groups.Code))
