package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.InsertFrom(rows.From(models.WriteRecords.Query()), models.WriteRecords.Query()).Select(rows.MapInsert(models.WriteRecords.Name, expr.Value(models.Users.Email)))
