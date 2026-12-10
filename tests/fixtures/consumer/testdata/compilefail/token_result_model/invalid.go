package invalid

import (
	"anvil.test/consumer/authenticating"
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/auth/token"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/secret"
)

func bad(ctx context.Context, tokens *authenticating.UserTokens, raw secret.String) {
	var wrong token.Issued[models.Group, model.ID[models.Group]]
	wrong, _ = tokens.Refresh(ctx, raw)
	_ = wrong
}
