package compilefail

import "github.com/alexchangmy/anvil/database/postgres"

var _ = postgres.RoutingConfig{Read: postgres.DefaultConfig()}
