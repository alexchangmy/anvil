package invalid

import (
	"anvil.test/consumer/authenticating"
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/auth/token"
	"github.com/alexchangmy/anvil/model"
)

func bad(ctx context.Context, tokens *authenticating.UserTokens, proof auth.Proof[models.User, model.ID[models.User]]) {
	_, _ = tokens.Issue(ctx, proof, token.IssueOptions[models.Group]{})
}
