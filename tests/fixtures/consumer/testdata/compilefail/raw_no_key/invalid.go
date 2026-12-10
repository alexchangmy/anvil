package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/redis/raw"
)

func wrong(s *raw.Store) {
	_, _ = raw.NewCommand("GET", raw.DecodeString()).Run(context.Background(), s)
}
