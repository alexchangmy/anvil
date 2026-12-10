package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.OnConflictKeys[models.User](expr.Key(expr.AsSelected(expr.Row(expr.Value(models.Users.Age)))))
