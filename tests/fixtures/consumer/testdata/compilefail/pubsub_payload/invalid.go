package invalid

import (
	"anvil.test/consumer/messaging"
	"anvil.test/consumer/mutatorqueries"
	"context"
	"github.com/alexchangmy/anvil/model"
)

func wrong(t messaging.MemberChanges, id model.ID[mutatorqueries.Member]) {
	_, _ = t.Publish(context.Background(), id, mutatorqueries.Member{})
}
