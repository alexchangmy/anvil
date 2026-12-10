package invalid

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/rediscommands"
	"context"
	"github.com/alexchangmy/anvil/model"
)

func wrong(keys rediscommands.MemberKeys, id model.ID[models.User]) {
	_, _ = keys.For(context.Background(), id)
}
