package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = expr.Over(expr.Count[models.Order](), expr.WindowFor(rows.ModelScope(models.Users.Query())).Named("users"))
