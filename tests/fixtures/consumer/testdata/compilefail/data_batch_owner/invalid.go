package invalid

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/redisdata"
	"context"
	"github.com/alexchangmy/anvil/model"
)

func wrong(s redisdata.MemberGroups, id model.ID[models.User]) {
	_, _ = s.DeleteMany(context.Background(), id)
}
