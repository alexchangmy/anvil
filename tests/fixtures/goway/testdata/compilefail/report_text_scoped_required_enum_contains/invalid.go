package report_text_scoped_required_enum_contains

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = expr.TextContains(expr.TextRowAt(rows.ModelScope(models.Users.Query()), models.Users.Status), models.StatusActive)
