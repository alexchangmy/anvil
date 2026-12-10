package invalid

import (
	h "anvil.test/goway/models/hooks"
	m "anvil.test/goway/models/mutators"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/foundation"
	"github.com/alexchangmy/anvil/value"
)

var _ = context.Background
var _ *database.DB
var _ foundation.Resolver
var _ value.Optional[h.Member]
var _ m.Member
var _ orm.Hooks[h.Member]

func invalid(r *foundation.Registrar, pool foundation.Key[*database.DB]) {
	_ = orm.RegisterObserver(r, pool, orm.NewObserver[m.Member]("wrong"), func(foundation.Resolver) (func() orm.Hooks[h.Member], error) {
		return func() orm.Hooks[h.Member] { return orm.Hooks[h.Member]{} }, nil
	})
}
