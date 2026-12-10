package having_in_where

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.Where(models.Orders.Query(), expr.GtValue(expr.Count[models.Order](), 1))
