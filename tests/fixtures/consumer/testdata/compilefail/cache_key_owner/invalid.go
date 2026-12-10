package invalid

import (
	"anvil.test/consumer/caching"
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/model"
)

func wrong(c caching.Profiles, id model.ID[models.User]) { _, _, _ = c.Get(context.Background(), id) }
