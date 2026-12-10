package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
)

func wrong() {
	_ = orm.ChunkByKey(nil, nil, models.Users.Query(), models.Users.ID, 2, func([]models.Order) error { return nil })
}
