package invalid

import (
	h "anvil.test/goway/models/hooks"
	n "anvil.test/goway/models/reads"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/foundation"
)

var _ = context.Background
var _ *database.DB
var _ *foundation.Registrar
var _ h.Member
var _ n.Member

func invalid(r *foundation.Registrar, pool foundation.Key[*database.DB]) {
	_ = orm.RegisterRetrievalObserver(r, pool, orm.NewRetrievalObserver[h.KeyedMember]("read"), func(foundation.Resolver) (func() orm.RetrievalHooks[h.Member], error) { return nil, nil })
}
