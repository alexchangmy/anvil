package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.DistinctOnScalarValues(rows.SelectScalar(rows.From(models.Users.Query()), expr.AsSelected(expr.Count[models.User]())), expr.Key(expr.AsSelected(expr.Count[models.Order]())))
