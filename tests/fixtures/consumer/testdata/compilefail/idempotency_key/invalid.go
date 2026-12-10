package invalid

import (
	fixture "anvil.test/consumer/idempotenthttp"
	"context"
	"github.com/alexchangmy/anvil/idempotency"
)

func bad(ctx context.Context, op idempotency.Operation[fixture.Submission, fixture.Receipt], scope idempotency.Scope, fn idempotency.Handler[fixture.Submission, fixture.Receipt]) {
	_, _ = op.Run(ctx, scope, "raw-key", fixture.Submission{}, fn)
}
