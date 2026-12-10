package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var invalid = rows.RowLock[models.User](rows.RowLock[models.Country]{})
