package invalid

import "anvil.test/consumer/models"

var invalid = models.Orders.Query().With(models.UserValues.OrderCount)
