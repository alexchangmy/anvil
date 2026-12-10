// Package messaging verifies ephemeral typed publication through Anvil.
package messaging

import (
	"context"

	"anvil.test/consumer/mutatorqueries"
	"github.com/alexchangmy/anvil/keyspace"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/pubsub"
)

// doc-example:begin pubsub-1
// MemberChange is a declared transport snapshot. It does not serialize the model.
type MemberChange struct{ Email DisplayEmail }

var MemberChanged = pubsub.Define[model.ID[Member], MemberChange]("member-changed", 1, keyspace.TextKeys[model.ID[Member]]())

// doc-example:end pubsub-1

type MemberChanges = pubsub.Topic[model.ID[Member], MemberChange]

func Bind(broker *pubsub.Broker) (MemberChanges, error) { return MemberChanged.Bind(broker) }

// PublishMember deliberately selects the getter while preserving stored identity.
func PublishMember(ctx context.Context, topic MemberChanges, member mutatorqueries.Member) (uint64, error) {
	email, err := member.AccessEmail()
	if err != nil {
		return 0, err
	}
	return topic.Publish(ctx, member.ID, MemberChange{Email: email})
}
func SubscribeMember(ctx context.Context, topic MemberChanges, id model.ID[mutatorqueries.Member]) (*pubsub.Subscription[MemberChange], error) {
	return topic.Subscribe(ctx, id)
}
func ReceiveMember(ctx context.Context, subscription *pubsub.Subscription[MemberChange]) (MemberChange, error) {
	return subscription.Receive(ctx)
}
