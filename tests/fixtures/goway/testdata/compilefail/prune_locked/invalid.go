package invalid

import (
	h "anvil.test/goway/models/hooks"
	"context"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = func() { _, _ = orm.PruneBatch(context.Background(), nil, orm.Lock(h.Members.Query()), 1, false) }
