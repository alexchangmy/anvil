package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"

	"github.com/alexchangmy/anvil/decimal"
)

var invalid orm.AggregateRelation[models.User, decimal.Decimal] = models.UserValues.OrderTotal
