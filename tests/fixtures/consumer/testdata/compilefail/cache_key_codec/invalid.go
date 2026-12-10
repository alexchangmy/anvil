package invalid

import (
	"anvil.test/consumer/caching"
	"anvil.test/consumer/mutatorqueries"
	"github.com/alexchangmy/anvil/cache"
	"github.com/alexchangmy/anvil/keyspace"
	"github.com/alexchangmy/anvil/model"
)

var wrong = cache.Define[model.ID[mutatorqueries.Member], caching.Profile]("profiles", keyspace.StringKeys[string](), cache.JSON[caching.Profile]())
