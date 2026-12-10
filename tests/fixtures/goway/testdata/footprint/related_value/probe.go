package related_value

import (
	"context"

	"anvil.test/goway/models"

	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

func Run(ctx context.Context, ex database.Executor) ([]rows.Annotated[models.User, int64], error) {
	count := expr.RelatedValue(models.UserRelations.Orders, expr.Count[models.Order]())
	q := expr.OrderBy(expr.Where(models.Users.Query().With(models.UserRelations.Orders), expr.Gte(expr.OrderRow(count), 1)), expr.Desc(count))
	annotated := rows.WithValue(q, count)
	if _, err := rows.CompileRead(annotated); err != nil {
		return nil, err
	}
	return rows.ReadRecord(annotated).All(ctx, ex)
}
