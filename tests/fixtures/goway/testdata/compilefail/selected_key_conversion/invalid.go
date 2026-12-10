package selected_key_conversion

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.ProjectionKey[models.Order](expr.Key(expr.AsSelected(expr.Row(expr.Value(models.Users.Age)))))
