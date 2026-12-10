package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.UpdateFrom(models.WriteRecords.Query(), rows.From(models.Users.Query())).Select(rows.MapUpdate(models.WriteRecords.Name, expr.Value(models.WriteRecords.Name)))
