package terminal_prune

import (
	m "anvil.test/goway/models/hooks"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

func Run(ctx context.Context, db database.Transactor, mass bool) (int64, error) {
	return orm.ForcePruneBatch(ctx, db, m.Members.Query().OnlyTrashed(), m.Members.Soft, 100, mass)
}
