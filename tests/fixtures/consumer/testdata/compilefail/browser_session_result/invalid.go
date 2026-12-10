package invalid

import (
	"anvil.test/consumer/authenticating"
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/auth/session"
	"github.com/alexchangmy/anvil/model"
)

func bad(ctx context.Context, web *authenticating.Browser) {
	var wrong session.Info[models.Group, model.ID[models.Group]]
	wrong, _ = web.Rotate(ctx)
	_ = wrong
}
