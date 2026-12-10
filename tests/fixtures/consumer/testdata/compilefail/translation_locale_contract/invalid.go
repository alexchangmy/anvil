package invalid

import (
	"anvil.test/consumer/profiles"
	"context"
	"github.com/alexchangmy/anvil/translations"
)

func invalid(manager *translations.Manager, profile profiles.Profile, raw string) {
	_ = profiles.Label.Set(context.Background(), manager, profiles.ProfileIdentity.ReferenceOf(profile), raw, "text")
}
