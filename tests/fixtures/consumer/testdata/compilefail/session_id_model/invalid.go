package invalid

import (
	"anvil.test/consumer/authenticating"
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/auth/session"
	"github.com/alexchangmy/anvil/model"
)

func bad(ctx context.Context, sessions *authenticating.UserSessions, ref model.Reference[models.User, model.ID[models.User]], id session.ID[models.Group]) {
	_, _ = sessions.RevokeID(ctx, ref, id)
}
