package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

func wrong() {
	p, _ := orm.SimplePaginate(nil, nil, models.Users.Query(), orm.Page(1, 2))
	var _ orm.SimplePage[models.Order] = p
}
