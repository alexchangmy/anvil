package invalid

import (
	"anvil.test/consumer/caching"
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/cache"
	"github.com/alexchangmy/anvil/model"
)

func wrong(c caching.Profiles, id model.ID[models.User]) {
	_, _ = c.Remember(context.Background(), id, cache.Forever(), func(context.Context) (caching.Profile, error) { return caching.Profile{}, nil })
}
