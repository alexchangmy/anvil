package invalid

import (
	a "anvil.test/goway/models/identity"
	"context"
	"github.com/alexchangmy/anvil/auth/passwordreset"
	"github.com/alexchangmy/anvil/model"
)

func invalid(ctx context.Context, reset *passwordreset.Reset[a.Member, model.ID[a.Member]], other a.Other) {
	reset.Issue(ctx, a.OtherIdentity.ReferenceOf(other))
}
