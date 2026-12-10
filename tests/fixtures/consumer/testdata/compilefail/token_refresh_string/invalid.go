package invalid

import (
	"anvil.test/consumer/authenticating"
	"context"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

func bad(ctx context.Context, tokens *authenticating.UserTokens, request anvilhttp.RefreshTokenRequest) {
	tokens.Refresh(ctx, request.RefreshToken)
}
