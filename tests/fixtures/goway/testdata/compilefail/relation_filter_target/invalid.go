package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.RelationFilter(models.UserRelations.Orders, expr.TextContains(expr.TextRow(models.Users.Email), "x"))
