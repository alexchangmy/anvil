package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var records = rows.ConflictRowsOf(models.Users.Query())
var _ = models.Users.Query().Where(expr.Eq(expr.At(records.Proposed(), models.Users.Age), 10))
