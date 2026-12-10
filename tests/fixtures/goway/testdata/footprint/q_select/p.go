package q_select

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

func F() rows.Query[models.Order, int64] {
	return rows.SelectValue(models.Orders.Query(), models.Orders.TotalCents)
}
