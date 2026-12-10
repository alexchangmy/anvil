package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var _, _ = orm.CursorPaginate(nil, nil, models.Users.Query(), orm.CursorRequest[models.Order]{Size: 2})
