package invalid

import (
	"anvil.test/consumer/messaging"
	"anvil.test/consumer/mutatorqueries"
	"context"
	"github.com/alexchangmy/anvil/pubsub"
)

func wrong(s *pubsub.Subscription[messaging.MemberChange]) {
	var model mutatorqueries.Member
	model, _ = s.Receive(context.Background())
	_ = model
}
