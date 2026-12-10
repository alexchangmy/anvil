package invalid

import (
	"anvil.test/consumer/authenticating"
	"context"
)

func bad(ctx context.Context, tokens *authenticating.UserTokens, raw string) {
	_, _ = tokens.Refresh(ctx, raw)
}
