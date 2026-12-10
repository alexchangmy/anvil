package result_cursor

import (
	"context"
	"github.com/alexchangmy/anvil/database/orm"

	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
	"github.com/alexchangmy/anvil/value"
)

func Read(ctx context.Context, db database.Executor) (orm.CursorPage[models.Order], error) {
	c := rows.CursorFor(rows.ModelRecord(models.Orders.Query()))
	return c.UniqueBy(expr.Group(expr.At(c.Scope(), models.Orders.ID))).Paginate(ctx, db, orm.CursorRequest[models.Order]{Size: 10})
}
func Nullable(ctx context.Context, db database.Executor) (orm.CursorPage[value.Nullable[string]], error) {
	c := rows.ValueCursorFor(rows.Values(rows.SelectScalar(rows.From(models.Users.Query()), expr.AsSelected(expr.Row(expr.Value(models.Users.Nickname))))))
	return c.UniqueBy(expr.Group(c.Value())).Paginate(ctx, db, orm.CursorRequest[value.Nullable[string]]{Size: 10})
}
