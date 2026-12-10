package invalid

import (
	"anvil.test/consumer/profiles"
	"context"
	"github.com/alexchangmy/anvil/countries"
	"github.com/alexchangmy/anvil/extensions"
)

func invalid(store *extensions.Store, profile profiles.Profile) {
	_, _ = countries.Find(context.Background(), store, profile.ID)
}
