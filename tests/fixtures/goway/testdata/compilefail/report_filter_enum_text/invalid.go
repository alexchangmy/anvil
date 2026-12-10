package report_filter_enum_text

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.TextContains[models.User, models.Status](expr.CompareRow(expr.Value(models.Users.Status)), models.StatusActive)
