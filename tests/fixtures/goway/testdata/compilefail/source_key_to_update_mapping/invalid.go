package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var source = rows.MatchNullableSource(models.Users.Email, expr.Value(models.Users.Nickname))
var _ = orm.UpdateMapping[models.User, models.User](source)
