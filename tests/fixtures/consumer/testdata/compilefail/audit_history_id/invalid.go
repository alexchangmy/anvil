package invalid

import (
	"anvil.test/consumer/auditqueries"
	"context"
	"github.com/alexchangmy/anvil/audit"
	"github.com/alexchangmy/anvil/database"
)

func invalid(ctx context.Context, db *database.DB, r *audit.Recorder, id audit.ModelID[auditqueries.Label]) {
	_, _ = audit.FindModel(ctx, db, r, auditqueries.AccountIdentity.ReferenceOf(auditqueries.Account{}), id)
}
