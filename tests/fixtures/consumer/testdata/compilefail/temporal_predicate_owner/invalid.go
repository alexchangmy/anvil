package invalid

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/temporalqueries"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

func invalid() {
	f := temporalqueries.Samples
	_ = expr.Where(models.Users.Query(), expr.Eq(expr.Year(expr.Value(f.Date)), 2024))
}
