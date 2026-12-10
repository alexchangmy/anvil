package invalid

import (
	"anvil.test/consumer/caching"
	"anvil.test/consumer/mutatorqueries"
	"context"
	"github.com/alexchangmy/anvil/model"
	"time"
)

func wrong(c caching.Profiles, id model.ID[mutatorqueries.Member]) {
	_ = c.Put(context.Background(), id, caching.Profile{}, time.Minute)
}
