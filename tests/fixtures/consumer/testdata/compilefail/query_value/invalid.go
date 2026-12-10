package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import "anvil.test/consumer/models"

var invalid = orm.Eq(models.Users.Email, 42)
