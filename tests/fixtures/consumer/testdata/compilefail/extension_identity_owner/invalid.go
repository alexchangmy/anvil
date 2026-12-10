package invalid

import (
	"anvil.test/consumer/articles"
	"anvil.test/consumer/profiles"
	"github.com/alexchangmy/anvil/database/orm"
)

var invalid = orm.IdentityOf(profiles.Profiles.Table, articles.Authors.Key())
