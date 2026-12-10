package invalid

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/redisdata"
	"context"
	"github.com/alexchangmy/anvil/cache"
	"github.com/alexchangmy/anvil/model"
)

func wrong(s redisdata.MemberGroups, id model.ID[models.User]) {
	_, _ = s.Expire(context.Background(), id, cache.Forever())
}
