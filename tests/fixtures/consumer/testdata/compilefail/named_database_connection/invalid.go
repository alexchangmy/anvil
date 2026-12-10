package invalid

import (
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/redis"
)

func invalid(connections *database.Connections) {
	_, _ = connections.Connection(redis.ConnectionName("default"))
}
