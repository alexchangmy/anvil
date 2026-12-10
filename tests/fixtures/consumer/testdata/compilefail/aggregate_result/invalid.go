package invalid

import "anvil.test/consumer/models"

var invalid = models.UserValues.OrderCount.Using(models.UserValues.OrderTotal)
