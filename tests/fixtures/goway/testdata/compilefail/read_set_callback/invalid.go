package fail

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.EachRead(context.Background(), nil, rows.ReadSet(rows.Union(rows.ModelRecord(models.Orders.Query()), rows.ModelRecord(models.Orders.Query()))), func(int64) error { return nil })
