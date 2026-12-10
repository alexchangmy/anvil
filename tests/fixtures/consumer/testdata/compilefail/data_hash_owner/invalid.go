package invalid

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/redisdata"
	"context"
	"github.com/alexchangmy/anvil/model"
)

func wrong(h redisdata.Profiles, id model.ID[models.User]) {
	_, _, _ = h.Get(context.Background(), id, redisdata.DisplayProfile)
}
