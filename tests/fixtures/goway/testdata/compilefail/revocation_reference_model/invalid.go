package invalid

import (
	a "anvil.test/goway/models/identity"
	"context"
	"github.com/alexchangmy/anvil/auth/session"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/model"
)

func invalid(ctx context.Context, tx *database.Tx, sessions *session.Sessions[a.Member, model.ID[a.Member]], other a.Other) {
	sessions.RevokeAllIn(ctx, tx, a.OtherIdentity.ReferenceOf(other))
}
