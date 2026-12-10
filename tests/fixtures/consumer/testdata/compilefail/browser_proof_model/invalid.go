package invalid

import (
	"anvil.test/consumer/authenticating"
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/auth/session"
	"github.com/alexchangmy/anvil/model"
)

func bad(ctx context.Context, web *authenticating.Browser, proof auth.Proof[models.Group, model.ID[models.Group]]) {
	_, _ = web.Login(ctx, proof, session.IssueOptions{})
}
