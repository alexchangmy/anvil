package wrong_relation

import (
	"anvil.test/goway/models"
)

func F() { models.Orders.Query().With(models.UserRelations.Orders) }
