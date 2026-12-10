package invalid

import (
	"anvil.test/consumer/profiles"
	"context"
	"github.com/alexchangmy/anvil/metadata"
)

func invalid(manager *metadata.Manager, profile profiles.Profile) {
	_ = profiles.PreferencesKey.Set(context.Background(), manager, profiles.ProfileIdentity.ReferenceOf(profile), "raw JSON")
}
