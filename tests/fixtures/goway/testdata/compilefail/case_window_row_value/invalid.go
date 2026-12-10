package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = expr.When(expr.Eq(expr.Value(models.Users.Age), 0), expr.RowNumber(expr.WindowFor(rows.ModelScope(models.Users.Query()))))
