package invalid

import (
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/database/orm"
)

var invalid, _ = orm.CursorPaginate(context.Background(), nil, models.Users.Query(), orm.CursorRequest[models.Order]{Size: 2})
