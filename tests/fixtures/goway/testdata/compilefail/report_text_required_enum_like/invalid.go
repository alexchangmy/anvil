package report_text_required_enum_like

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.TextLike(expr.TextRow(models.Users.Status), models.StatusActive)
