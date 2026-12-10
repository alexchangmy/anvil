package invalid

import (
	"anvil.test/consumer/caching"
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/cache"
	"github.com/alexchangmy/anvil/model"
)

func wrong(counts caching.ViewCounts, id model.ID[models.User]) {
	_, _ = counts.Increment(context.Background(), id, 1, cache.Forever())
}
