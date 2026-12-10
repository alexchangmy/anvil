package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = models.Users.Query().Where(expr.RowNumber(expr.WindowFor(rows.ModelScope(models.Users.Query()))))
