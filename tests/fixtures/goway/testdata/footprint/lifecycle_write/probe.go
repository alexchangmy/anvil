package lifecycle_write

import (
	h "anvil.test/goway/models/hooks"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

func Update(ctx context.Context, db *database.DB) (h.Member, error) {
	return orm.Update(ctx, db, h.Members.Table.Query(), h.Members.Table.Key(), 1, orm.Set(h.Members.Name, "name"))
}
func Register(observer orm.Observer[h.Member]) {
	_, _ = observer.Declare(func() orm.Hooks[h.Member] { return h.LocalHooks() })
}
