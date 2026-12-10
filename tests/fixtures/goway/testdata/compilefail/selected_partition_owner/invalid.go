package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = expr.WindowFor(rows.ModelScope(models.Users.Query())).PartitionByValues(expr.Key(expr.AsSelected(expr.Count[models.Order]())))
