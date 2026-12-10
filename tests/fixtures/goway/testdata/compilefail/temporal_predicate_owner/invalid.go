package invalid

import (
	"anvil.test/goway/models"
	"anvil.test/goway/models/scalars"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

type other struct{}

func invalid() {
	_ = expr.Where(models.Users.Query(), expr.Eq(expr.Year(expr.Value(scalars.Records.Date)), 2024))
}
