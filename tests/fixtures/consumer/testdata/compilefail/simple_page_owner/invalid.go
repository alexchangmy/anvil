package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
)

func wrong() {
	p, _ := orm.SimplePaginate(nil, nil, models.Users.Query(), orm.PageRequest{})
	var _ orm.SimplePage[models.Order] = p
}
