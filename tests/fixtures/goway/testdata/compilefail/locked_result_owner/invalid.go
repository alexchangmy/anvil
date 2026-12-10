package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
)

func invalid() ([]models.Order, error) {
	return orm.AllLocked(nil, nil, orm.Lock(models.Users.Query()))
}
