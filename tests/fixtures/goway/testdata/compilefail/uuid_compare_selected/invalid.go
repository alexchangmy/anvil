package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/model"
)

var _ = expr.UUIDGreater(expr.AsSelected(expr.Row(expr.Value(models.Orders.ID))), model.ID[models.Order]{})
