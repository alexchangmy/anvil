package invalid

import (
	"anvil.test/consumer/linkqueries"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/model"
)

var wrong model.ID[linkqueries.Group] = orm.IdentityOf(linkqueries.Groups.Table, linkqueries.Groups.Key()).ReferenceOf(linkqueries.Group{}).Key()
