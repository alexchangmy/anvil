package report_reads

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

func Read(ctx context.Context, ex database.Executor, yield func(int64) error) error {
	q := rows.ReorderUnwindowed(rows.SelectValue(models.Orders.Query(), models.Orders.TotalCents), expr.Asc(expr.Value(models.Orders.ID)))
	if _, err := rows.CompileRead(rows.Read(q)); err != nil {
		return err
	}
	if err := rows.PreflightRead(ctx, rows.Read(q)); err != nil {
		return err
	}
	if _, err := rows.Read(q).Count(ctx, ex); err != nil {
		return err
	}
	if _, err := rows.Read(q).Paginate(ctx, ex, orm.Page(1, 20)); err != nil {
		return err
	}
	if _, err := rows.Read(q).SimplePaginate(ctx, ex, orm.Page(1, 20)); err != nil {
		return err
	}
	return rows.EachRead(ctx, ex, rows.Read(q), yield)
}
