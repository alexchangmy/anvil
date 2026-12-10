package report_text_required_enum_gt

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.Gt(expr.TextRow(models.Users.Status), models.StatusActive)
