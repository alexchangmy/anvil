package invalid

import (
	"anvil.test/consumer/multifactor"
	"anvil.test/consumer/profiles"
	"context"
	"github.com/alexchangmy/anvil/database"
)

func invalid(ctx context.Context, tx *database.Tx, f *multifactor.Factors, u profiles.Profile) {
	_, _ = f.RetireIn(ctx, tx, profiles.ProfileIdentity.ReferenceOf(u))
}
