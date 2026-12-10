package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/cache"
	"github.com/alexchangmy/anvil/pubsub"
)

func wrong(b pubsub.Backend, key cache.EntryKey) {
	_, _ = b.Publish(context.Background(), key, []byte("x"))
}
