package invalid

import (
	"anvil.test/consumer/recovering"
	"context"
)

func wrong(ctx context.Context, requests *recovering.ResetRequests) {
	_ = requests.Request(ctx, int64(42))
}
