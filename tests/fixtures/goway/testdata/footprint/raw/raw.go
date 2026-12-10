package raw

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

func Models(ctx context.Context, ex database.Executor) ([]models.Order, error) {
	return orm.Raw(ctx, ex, models.Orders.Table, "SELECT * FROM orders")
}

type Summary struct{ ID int64 }

var schema = rows.Define(func(b rows.Builder[Summary], r *Summary) rows.Row[Summary] { rows.NumberOf(b, &r.ID); return b.Row() })

func Summaries(ctx context.Context, ex database.Executor) ([]Summary, error) {
	return rows.Raw(ctx, ex, schema, "SELECT id FROM orders")
}
