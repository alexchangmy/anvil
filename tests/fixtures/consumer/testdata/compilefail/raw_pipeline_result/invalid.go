package invalid

import (
	"github.com/alexchangmy/anvil/redis/raw"
)

func wrong(r raw.Result[int64]) (string, error) { return r.Value() }
