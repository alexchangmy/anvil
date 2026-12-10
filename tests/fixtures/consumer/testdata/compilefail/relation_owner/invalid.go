package invalid

import "anvil.test/consumer/models"

var invalid = models.Users.Query().With(models.OrderLinks.Buyer)
