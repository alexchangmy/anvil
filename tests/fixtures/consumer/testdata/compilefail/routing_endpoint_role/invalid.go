package compilefail

import "github.com/alexchangmy/anvil/database"

var endpoint string
var _ = database.PoolHealth{Role: endpoint}
