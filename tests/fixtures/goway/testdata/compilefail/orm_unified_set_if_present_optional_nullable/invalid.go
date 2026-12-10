package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/value"
)

var opt value.Optional[value.Nullable[string]]
var _ = orm.SetIfPresent(nil, models.Users.Nickname, opt)
