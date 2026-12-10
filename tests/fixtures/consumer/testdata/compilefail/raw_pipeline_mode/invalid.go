package invalid

import (
	"github.com/alexchangmy/anvil/redis/raw"
)

func wrong() { _, _ = raw.NewPipeline(true) }
