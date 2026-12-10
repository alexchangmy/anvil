package report_text_nullable_enum_like

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var field orm.NullableEnum[models.User, models.Status]

var _ = expr.NullableTextLike(expr.TextNullableRow(field), models.StatusActive)
