package fail

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.EachRead(context.Background(), nil, rows.ReadScalar(rows.SelectScalar(rows.From(models.Orders.Query()), expr.AsSelected(expr.Row(expr.Value(models.Orders.TotalCents))))), func(models.Order) error { return nil })
