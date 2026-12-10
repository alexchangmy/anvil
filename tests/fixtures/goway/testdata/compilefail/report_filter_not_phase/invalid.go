package report_filter_not_phase

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.Not(expr.GtValue(expr.Count[models.User](), 0))
