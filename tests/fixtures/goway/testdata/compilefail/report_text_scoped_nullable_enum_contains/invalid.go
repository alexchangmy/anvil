package report_text_scoped_nullable_enum_contains

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var field orm.NullableEnum[models.User, models.Status]

var _ = expr.NullableTextContains(expr.TextNullableRowAt(rows.ModelScope(models.Users.Query()), field), models.StatusActive)
