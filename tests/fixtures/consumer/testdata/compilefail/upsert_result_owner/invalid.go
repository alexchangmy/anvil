package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/value"
)

func wrong() {
	item, _ := orm.Upsert(nil, nil, models.Users.Query(), orm.OnConflict[models.User]().DoNothing())
	var _ value.Optional[models.Order] = item
}
