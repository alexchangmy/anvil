package invalid

import (
	"github.com/alexchangmy/anvil/redis/raw"
)

func wrong(p *raw.Pipeline) { _, _ = raw.Queue(p, raw.NewCommand("GET", raw.DecodeString())) }
