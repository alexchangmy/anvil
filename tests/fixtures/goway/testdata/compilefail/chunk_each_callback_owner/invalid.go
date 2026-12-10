package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
)

func wrong() {
	_ = orm.EachChunked(nil, nil, models.Users.Query(), 2, func(models.Order) error { return nil })
}
