package report_text_required_enum_value

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.TextContains(expr.TextRow(expr.Value(models.Users.Status)), models.StatusActive)
