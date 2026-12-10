package report_filter_relation_owner

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.Has(models.UserRelations.Orders, expr.ModelPredicate(orm.Gt(models.Users.Age, 1)))
