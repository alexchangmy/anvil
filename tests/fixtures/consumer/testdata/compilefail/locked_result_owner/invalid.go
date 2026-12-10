package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import "anvil.test/consumer/models"

func invalid() ([]models.Order, error) {
	return orm.AllLocked(nil, nil, orm.Lock(models.Users.Query()))
}
