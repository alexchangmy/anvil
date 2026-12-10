package aggregate_forged_ordered_sum

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

type forgedOrdered struct {
	orm.Enum[models.User, models.Level]
}

func (forgedOrdered) Gt(models.Level) orm.Predicate[models.User] {
	return orm.Predicate[models.User]{}
}

// A same-spelled private method belongs to this package, not orm.
func (forgedOrdered) orderedColumn() {}

var _ = expr.Sum[models.User, models.Level, models.Level](forgedOrdered{models.Users.Level})
