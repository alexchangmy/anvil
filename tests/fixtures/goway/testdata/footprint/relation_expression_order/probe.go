package relation_expression_order

import (
	"anvil.test/goway/models"
	j "anvil.test/goway/models/joined"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

func Direct() orm.Query[models.User] {
	r := models.UserRelations.Orders
	return models.Users.Query().With(r.OrderBy(expr.RelationOrder(r, expr.Asc(expr.Negate(expr.Value(models.Orders.TotalCents))))))
}
func Joined() orm.Query[j.Parent] {
	r := j.Peers
	return j.Parents.Query().With(r.OrderBy(expr.RelationOrder(r, expr.Asc(expr.Negate(expr.Value(j.Targets.Rank))))).OrderByPivot(expr.RelationPivotOrder(r, expr.Asc(expr.Lower(expr.Value(j.Pivots.Role))))))
}
