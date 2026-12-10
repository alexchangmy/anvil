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
var _ = orm.RetrievalHooks[h.Member]{Retrieved: func(context.Context, database.Executor, h.KeyedMember) error { return nil }}
