package invalid

import (
	"anvil.test/consumer/articles"
	"anvil.test/consumer/profiles"
	"context"
	"github.com/alexchangmy/anvil/metadata"
)

func invalid(manager *metadata.Manager, other articles.Author) {
	_, _ = profiles.PreferencesKey.Get(context.Background(), manager, articles.AuthorIdentity.ReferenceOf(other))
}
