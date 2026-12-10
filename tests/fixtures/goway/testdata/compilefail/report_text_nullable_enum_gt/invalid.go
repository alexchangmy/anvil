package report_text_nullable_enum_gt

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var field orm.NullableEnum[models.User, models.Status]

var _ = expr.NullableGt(expr.TextNullableRow(field), models.StatusActive)
