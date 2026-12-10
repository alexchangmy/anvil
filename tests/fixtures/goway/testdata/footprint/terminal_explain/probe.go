package terminal_explain

import (
	m "anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

func Plan(ctx context.Context, db database.Executor) (orm.Plan, error) {
	return orm.Explain(ctx, db, m.Users.Query())
}
func Locked(ctx context.Context, tx *database.Tx) (orm.Plan, error) {
	return rows.ExplainAnalyzeTransaction(ctx, tx, rows.ForUpdate(rows.Read(rows.FromModel(m.Users.Query()))))
}
