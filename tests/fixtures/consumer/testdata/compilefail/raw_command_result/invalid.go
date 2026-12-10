package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/redis/raw"
)

func wrong(c raw.Command[int64], s *raw.Store) (string, error) { return c.Run(context.Background(), s) }
