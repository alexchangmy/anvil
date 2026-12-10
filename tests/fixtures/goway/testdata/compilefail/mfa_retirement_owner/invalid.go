package invalid

import (
	a "anvil.test/goway/models/identity"
	"context"
	"github.com/alexchangmy/anvil/auth/mfa"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/model"
)

func invalid(ctx context.Context, tx *database.Tx, f *mfa.Factors[a.Member, model.ID[a.Member]], other a.Other) {
	_, _ = f.RetireIn(ctx, tx, a.OtherIdentity.ReferenceOf(other))
}
