package invalid

import (
	"github.com/alexchangmy/anvil/redis/raw"
)

func wrong(k raw.Key) { _ = raw.NewCommand("SET", raw.DecodeString()).Key(k).Arg("value") }
