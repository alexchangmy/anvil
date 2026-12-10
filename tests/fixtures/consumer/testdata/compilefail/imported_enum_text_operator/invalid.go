package invalid

import (
	"anvil.test/consumer/catalog"
	"github.com/alexchangmy/anvil/database/orm"
)

var invalid = orm.Like(catalog.Products.Status, "available%")
