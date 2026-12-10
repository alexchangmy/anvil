package invalid

import (
	"anvil.test/consumer/auditqueries"
	"context"
	"github.com/alexchangmy/anvil/audit"
	"github.com/alexchangmy/anvil/database"
)

func invalid(ctx context.Context, db *database.DB, r *audit.Recorder) {
	_, _ = auditqueries.Approved.Record(ctx, db, r, auditqueries.Approval{})
}
