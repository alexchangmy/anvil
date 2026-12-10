package invalid

import (
	"anvil.test/consumer/articles"
	"anvil.test/consumer/profiles"
	"context"
	"github.com/alexchangmy/anvil/translations"
)

func invalid(manager *translations.Manager, other articles.Author) {
	_ = profiles.Label.Set(context.Background(), manager, articles.AuthorIdentity.ReferenceOf(other), "en", "text")
}
