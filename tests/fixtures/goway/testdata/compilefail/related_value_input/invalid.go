package invalid

import (
	"anvil.test/goway/models"

	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.RelatedValue(models.UserRelations.Orders, expr.Sum(models.Users.Age))
