package invalid

import (
	"anvil.test/consumer/limiting"
	"anvil.test/consumer/mutatorqueries"
	"context"
	"github.com/alexchangmy/anvil/model"
)

func wrong(l limiting.MemberLimiter, id model.ID[mutatorqueries.Member], cost int64) {
	_, _ = l.Take(context.Background(), id, cost)
}
