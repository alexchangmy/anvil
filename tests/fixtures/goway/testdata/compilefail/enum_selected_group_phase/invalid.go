package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.GroupBy(rows.SelectValue(models.Users.Query(), models.Users.Age), expr.Key(expr.AsSelected(expr.CompareRow(expr.Value(models.Users.Status)))))
