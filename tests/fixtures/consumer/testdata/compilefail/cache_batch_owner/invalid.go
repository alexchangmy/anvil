package invalid

import (
	"anvil.test/consumer/caching"
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/model"
)

func wrong(c caching.Profiles, ids []model.ID[models.User]) {
	_, _ = c.ForgetMany(context.Background(), ids...)
}
