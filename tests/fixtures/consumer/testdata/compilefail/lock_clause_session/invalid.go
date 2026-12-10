package invalid

import (
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

func invalid(ctx context.Context, executor *database.Session) {
	_, _ = rows.LockRows(rows.ReadScalar(rows.SelectScalar(rows.From(models.Users.Query()), expr.AsSelected(expr.Row(expr.Value(models.Users.Email))))), rows.UpdateLock(rows.Target(rows.ModelScope(models.Users.Query())))).All(ctx, executor)
}
