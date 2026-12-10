package invalid

import (
	"anvil.test/consumer/coordination"
	"anvil.test/consumer/mutatorqueries"
	"context"
	"github.com/alexchangmy/anvil/lease"
	"github.com/alexchangmy/anvil/model"
	"time"
)

func wrong(l coordination.MemberLeases, id model.ID[mutatorqueries.Member]) {
	_, _ = l.WithProof(context.Background(), id, time.Second, 0, func(context.Context, lease.Owner) error { return nil })
}
