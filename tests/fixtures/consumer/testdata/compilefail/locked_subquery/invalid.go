package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

type alias struct{}

var invalid = rows.As[alias](orm.Lock(models.Users.Query()), "locked")
