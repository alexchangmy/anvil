package report_text_required_enum_contains

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.TextContains(expr.TextRow(models.Users.Status), models.StatusActive)
