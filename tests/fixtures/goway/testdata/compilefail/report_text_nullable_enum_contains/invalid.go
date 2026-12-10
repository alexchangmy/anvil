package report_text_nullable_enum_contains

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var field orm.NullableEnum[models.User, models.Status]

var _ = expr.NullableTextContains(expr.TextNullableRow(field), models.StatusActive)
