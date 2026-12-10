package report_text_scoped_required_enum_gt

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = expr.Gt(expr.TextRowAt(rows.ModelScope(models.Users.Query()), models.Users.Status), models.StatusActive)
