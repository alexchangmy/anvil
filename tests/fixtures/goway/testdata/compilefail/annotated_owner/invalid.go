package invalid

import (
	"anvil.test/goway/models"

	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.WithValue(models.Orders.Query(), expr.RelatedValue(models.UserRelations.Orders, expr.Count[models.Order]()))
