package invalid

import (
	"anvil.test/consumer/auditqueries"
	"context"
	"github.com/alexchangmy/anvil/audit"
	"github.com/alexchangmy/anvil/database"
)

func invalid(ctx context.Context, tx *database.Tx, r *audit.Recorder) {
	_, _ = auditqueries.Approved.Record(ctx, tx, r, "wrong payload")
}
