package invalid

import (
	"github.com/alexchangmy/anvil/redis/raw"
)

func wrong(d raw.Decoder[string]) raw.Builder[int64] { return raw.NewCommand("GET", d) }
