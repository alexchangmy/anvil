package invalid

import (
	"github.com/alexchangmy/anvil/redis"
	pgtest "github.com/alexchangmy/anvil/testkit/postgres"
	pgapp "github.com/alexchangmy/anvil/testkit/postgres/application"
)

func bad(scope *pgtest.Scope) { _ = pgapp.On(scope, redis.ConnectionName("redis")) }
