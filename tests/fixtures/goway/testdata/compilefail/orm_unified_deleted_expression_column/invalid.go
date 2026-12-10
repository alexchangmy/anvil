package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ models.User
var _ orm.ExpressionColumn[models.User, string, string]
