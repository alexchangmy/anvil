package invalid

import (
	fixture "anvil.test/consumer/idempotenthttp"
	"context"
	"github.com/alexchangmy/anvil/idempotency"
)

func bad(ctx context.Context, op idempotency.Operation[fixture.Submission, fixture.Receipt], scope idempotency.Scope, key idempotency.Key, fn idempotency.Handler[fixture.Submission, fixture.Receipt]) {
	_, _ = op.Run(ctx, scope, key, fixture.Receipt{}, fn)
}
