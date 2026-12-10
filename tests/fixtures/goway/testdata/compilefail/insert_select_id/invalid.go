package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
	"github.com/alexchangmy/anvil/model"
)

var destination orm.Primary[models.User, model.ID[models.User]]
var _ = rows.MapInsert(destination, expr.Value(models.Orders.ID))
