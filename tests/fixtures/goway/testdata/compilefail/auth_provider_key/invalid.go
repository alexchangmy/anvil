package invalid

import (
	a "anvil.test/goway/models/identity"
	"context"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

func invalid() {
	_ = auth.DefineProvider("members", a.MemberIdentity.ReferenceOf(a.Member{}), func(context.Context, model.ID[a.Other]) (value.Optional[a.Member], error) {
		return value.Optional[a.Member]{}, nil
	}, func(context.Context, a.Member) (bool, error) { return true, nil })
}
