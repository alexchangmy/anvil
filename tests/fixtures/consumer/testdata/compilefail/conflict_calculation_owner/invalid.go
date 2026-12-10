package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var records = rows.ConflictRowsOf(models.Users.Query())
var _ = rows.SetConflictValue(models.WriteRecords.Name, expr.At(records.Proposed(), models.Users.Email))
