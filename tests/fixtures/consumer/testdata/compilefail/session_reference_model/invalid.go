package invalid

import (
	"anvil.test/consumer/authenticating"
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/model"
)

func bad(ctx context.Context, sessions *authenticating.UserSessions, ref model.Reference[models.Group, model.ID[models.Group]]) {
	_, _ = sessions.List(ctx, ref)
}
