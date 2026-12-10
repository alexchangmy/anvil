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
var _ = orm.GlobalScope[h.KeyedMember](orm.Scope(h.Members.Table, "tenant", func(context.Context) (orm.Predicate[h.Member], error) {
	return orm.Eq(h.Members.Name, "name"), nil
}))
