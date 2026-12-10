package invalid

import (
	a "anvil.test/goway/models/identity"
	"context"
	"github.com/alexchangmy/anvil/countries"
	"github.com/alexchangmy/anvil/extensions"
)

func invalid(ctx context.Context, store *extensions.Store, member a.Member) {
	_, _ = countries.Find(ctx, store, member.ID)
}
