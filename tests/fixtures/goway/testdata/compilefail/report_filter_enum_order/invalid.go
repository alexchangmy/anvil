package report_filter_enum_order

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.Gt[models.User, models.Status](expr.CompareRow(expr.Value(models.Users.Status)), models.StatusActive)
