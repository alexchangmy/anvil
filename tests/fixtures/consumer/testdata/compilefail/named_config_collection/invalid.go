package invalid

import "github.com/alexchangmy/anvil/infrastructure"

var invalid = infrastructure.SettingsConfigKeys().Database.Connections.Set(infrastructure.RedisConnections{})
