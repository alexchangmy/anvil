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

var _, _ = orm.Compare(h.Members.Table, value.Set(h.Member{}), value.Set(h.Member{}), orm.Set(m.Members.Name, "wrong"))
