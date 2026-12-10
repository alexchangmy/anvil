package report_filter_or_phase

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.Or(expr.ModelPredicate(orm.Gt(models.Users.Age, 1)), expr.GtValue(expr.Count[models.User](), 0))
