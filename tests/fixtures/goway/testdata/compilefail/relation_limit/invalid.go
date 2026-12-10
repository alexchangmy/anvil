package invalid

import (
	"anvil.test/goway/models"
)

var _ = models.UserRelations.Orders.Limit(1)
