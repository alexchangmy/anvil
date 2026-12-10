package invalid

import (
	fixture "anvil.test/consumer/idempotenthttp"
	"context"
	"github.com/alexchangmy/anvil/idempotency"
)

func bad(ctx context.Context, op idempotency.Operation[fixture.Submission, fixture.Receipt], key idempotency.Key, fn idempotency.Handler[fixture.Submission, fixture.Receipt]) {
	_, _ = op.Run(ctx, "untrusted-header", key, fixture.Submission{}, fn)
}
