package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
)

func wrong() {
	_ = orm.EachByKey(nil, nil, models.Users.Query(), models.Users.ID, 2, func(models.Order) error { return nil })
}
