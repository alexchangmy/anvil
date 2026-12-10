package invalid

import (
	h "anvil.test/goway/models/hooks"
	"context"
	"github.com/alexchangmy/anvil/database/orm"
)

var q orm.Query[int]
var _ = func() { _, _ = orm.ForcePruneBatch(context.Background(), nil, q, h.Members.Soft, 1, false) }
