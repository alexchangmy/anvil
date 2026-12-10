package invalid

import (
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/auth"
)

func bad(ctx context.Context, p auth.Policy[models.User, models.Order], g auth.Guard[models.User], user models.User) {
	_ = p.Authorize(ctx, g, user)
}
