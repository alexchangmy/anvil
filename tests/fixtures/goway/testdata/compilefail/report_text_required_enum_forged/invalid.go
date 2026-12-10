package report_text_required_enum_forged

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

type forged struct {
	orm.Enum[models.User, models.Status]
}

func (forged) Contains(models.Status) orm.Predicate[models.User] { return orm.Predicate[models.User]{} }
func (forged) orderedColumn()                                    {}

var _ = expr.Gt(expr.TextRow[models.User, models.Status](forged{}), models.StatusActive)
