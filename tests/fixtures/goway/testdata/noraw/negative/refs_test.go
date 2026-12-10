package negative_test

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database"
	. "github.com/alexchangmy/anvil/database/orm/expr"
)

var scan = database.ScanOne
var selected = Raw[models.User, int64]("1") // want expr.Raw
