package report_filter_nullable_enum_gt

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var field orm.NullableEnum[models.User, models.Status]

var _ = expr.NullableGt[models.User, models.Status](expr.CompareNullableRow(expr.Value(field)), models.StatusActive)
