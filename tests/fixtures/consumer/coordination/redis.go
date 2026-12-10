package coordination

import (
	"anvil.test/consumer/caching"
	"github.com/alexchangmy/anvil/foundation"
	"github.com/alexchangmy/anvil/lease"
)

var Manager = foundation.NewKey[*lease.Manager]("member-leases")

// RedisModule depends explicitly on the existing connection provider. Reverse
// shutdown drains leases before that provider closes its client.
func RedisModule(config lease.Config, redisProvider foundation.ProviderID) foundation.Module {
	return lease.Module("member-leases", Manager, config, []foundation.ProviderID{redisProvider}, func(r foundation.Resolver) (lease.Backend, error) {
		return foundation.Resolve(r, caching.RedisConnection)
	})
}
