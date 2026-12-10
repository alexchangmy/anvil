package invalid

import (
	"anvil.test/consumer/models"

	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.DistinctRecord(rows.SelectRecord(rows.From(models.Users.Query()), rows.ModelScope(models.Users.Query()))).Update
