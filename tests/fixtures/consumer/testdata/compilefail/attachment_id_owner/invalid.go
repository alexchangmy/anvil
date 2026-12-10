package invalid

import (
	"anvil.test/consumer/articles"
	"anvil.test/consumer/profiles"
	"context"
	"github.com/alexchangmy/anvil/attachments"
)

func invalid(manager *attachments.Manager, profile profiles.Profile, id attachments.ID[articles.Author]) {
	_, _ = profiles.Avatar.Find(context.Background(), manager, profiles.ProfileIdentity.ReferenceOf(profile), id)
}
