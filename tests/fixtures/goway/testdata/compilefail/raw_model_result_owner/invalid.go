package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import "anvil.test/goway/models"

func invalid() ([]models.User, error) {
	return orm.Raw(nil, nil, models.Orders.Table, "SELECT * FROM orders")
}
