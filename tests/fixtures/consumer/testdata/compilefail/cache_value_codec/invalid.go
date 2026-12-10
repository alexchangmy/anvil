package invalid

import (
	"anvil.test/consumer/caching"
	"github.com/alexchangmy/anvil/cache"
	"github.com/alexchangmy/anvil/keyspace"
)

var wrong = cache.Define[string, caching.Profile]("profiles", keyspace.StringKeys[string](), cache.JSON[string]())
