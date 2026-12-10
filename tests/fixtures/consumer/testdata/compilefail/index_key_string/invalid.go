package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.OnConflictKeys[models.User]("email")
