package invalid

import (
	"anvil.test/consumer/articles"
	"anvil.test/consumer/profiles"
	"context"
	"github.com/alexchangmy/anvil/attachments"
)

func invalid(manager *attachments.Manager) {
	predicate, _ := attachments.Matching(context.Background(), manager, profiles.Avatar)
	_ = articles.Authors.Query().Where(predicate)
}
