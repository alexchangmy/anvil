package invalid

import (
	a "anvil.test/goway/models/identity"
	"github.com/alexchangmy/anvil/model"
)

var wrong model.Reference[a.Other, model.ID[a.Member]] = a.MemberIdentity.ReferenceOf(a.Member{})
