package invalid

import (
	"anvil.test/consumer/mutatorqueries"
	"anvil.test/consumer/redisdata"
	"context"
	"github.com/alexchangmy/anvil/model"
)

func wrong(s redisdata.MemberGroups, id model.ID[mutatorqueries.Member]) {
	_, _ = s.Add(context.Background(), id, id)
}
