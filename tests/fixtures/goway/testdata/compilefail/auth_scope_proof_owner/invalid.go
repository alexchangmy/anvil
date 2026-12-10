package invalid

import (
	a "anvil.test/goway/models/identity"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/model"
)

func invalid(member a.Member, scopes auth.AccessScopes[a.Other]) {
	_, _ = auth.NewScopedProof[a.Member, model.ID[a.Member]](a.MemberIdentity.ReferenceOf(member), auth.Authenticated, scopes)
}
