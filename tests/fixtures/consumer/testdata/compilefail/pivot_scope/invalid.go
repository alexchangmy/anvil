package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import "anvil.test/consumer/models"

var invalid = models.UserLinks.Groups.WherePivot(orm.Eq(models.Groups.Name, "member"))
