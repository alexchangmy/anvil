package invalid

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/rediscommands"
	"context"
	"github.com/alexchangmy/anvil/cache"
	"github.com/alexchangmy/anvil/model"
)

func wrong(k rediscommands.MemberKeys, id model.ID[models.User]) {
	_, _ = k.Expire(context.Background(), id, cache.Forever())
}
