package invalid

import (
	a "anvil.test/goway/models/identity"
	"github.com/alexchangmy/anvil/auth"
)

func invalid() { _, _ = auth.NewProof(a.MemberIdentity.ReferenceOf(a.Member{}), "authenticated") }
