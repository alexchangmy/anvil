package invalid

import (
	"github.com/alexchangmy/anvil/keyspace"
	"github.com/alexchangmy/anvil/ratelimit"
)

var wrong ratelimit.Declaration[string] = ratelimit.Define("requests", keyspace.SignedKeys[int64](), ratelimit.PerSecond(1))
