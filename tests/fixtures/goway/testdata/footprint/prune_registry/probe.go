package prune_registry

import (
	m "anvil.test/goway/models/hooks"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/prune"
)

func Run(ctx context.Context, db database.Transactor) (prune.Result, error) {
	r, err := prune.New(prune.ORMSoftModel("app.members", m.Members.Query().OnlyTrashed(), m.Members.Soft, prune.Lifecycle))
	if err != nil {
		return prune.Result{}, err
	}
	return r.Run(ctx, db, prune.DefaultOptions())
}
