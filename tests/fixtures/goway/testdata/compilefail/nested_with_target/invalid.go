package invalid

import (
	"anvil.test/goway/models"
)

var _ = models.UserRelations.Orders.With(models.UserRelations.Introducer)
