package infrastructure

import (
	"github.com/alexchangmy/anvil/keyspace"
	"github.com/alexchangmy/anvil/lease"
	"github.com/alexchangmy/anvil/redis"
)

// CoordinationDriver selects a coordination implementation.
type CoordinationDriver string

const (
	MemoryCoordination CoordinationDriver = "memory"
	// RedisCoordination keeps leases in the Redis connection named by CoordinationSettings.Redis, or the
	// default Redis connection when it is empty.
	RedisCoordination CoordinationDriver = "redis"
)

// CoordinationSettings configures coordination enablement, backend, leases, and capacity.
type CoordinationSettings struct {
	Enabled    bool
	Driver     CoordinationDriver
	Redis      redis.ConnectionName
	Config     lease.Config
	MaxEntries int
}

// DefaultCoordinationSettings returns default settings for in-memory coordination.
func DefaultCoordinationSettings() CoordinationSettings {
	return CoordinationSettings{Driver: MemoryCoordination, Config: lease.DefaultConfig(keyspace.Namespace{}), MaxEntries: 4096}
}
