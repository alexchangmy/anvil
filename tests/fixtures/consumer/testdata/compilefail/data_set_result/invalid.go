package invalid

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/mutatorqueries"
	"anvil.test/consumer/redisdata"
	"context"
	"github.com/alexchangmy/anvil/model"
)

func wrong(s redisdata.MemberGroups, id model.ID[mutatorqueries.Member]) []model.ID[models.User] {
	result, _ := s.Members(context.Background(), id)
	return result
}
