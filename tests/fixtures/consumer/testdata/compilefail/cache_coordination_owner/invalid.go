package invalid

import (
	"github.com/alexchangmy/anvil/cache"
	"github.com/alexchangmy/anvil/redis"
)

func wrong(client *redis.Client) {
	_, _ = cache.NewCoordinatedStore(client, cache.Config{}, cache.CoordinationConfig{})
}
