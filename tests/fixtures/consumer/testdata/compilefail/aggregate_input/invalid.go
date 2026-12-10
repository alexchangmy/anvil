package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var invalid = expr.Related(models.UserLinks.Orders, expr.Sum(models.Users.Age))
