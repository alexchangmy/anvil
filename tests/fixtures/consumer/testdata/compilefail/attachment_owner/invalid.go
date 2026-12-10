package invalid

import (
	"anvil.test/consumer/articles"
	"anvil.test/consumer/profiles"
	"context"
	"github.com/alexchangmy/anvil/attachments"
)

func invalid(manager *attachments.Manager, other articles.Author) {
	_, _ = profiles.Avatar.Replace(context.Background(), manager, articles.AuthorIdentity.ReferenceOf(other), attachments.Upload{})
}
