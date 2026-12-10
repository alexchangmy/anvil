package distinct_write

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.Distinct(rows.FromModel(models.Users.Query())).Update
