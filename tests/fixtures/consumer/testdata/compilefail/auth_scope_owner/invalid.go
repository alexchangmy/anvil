package invalid

import (
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/auth"
)

func bad(ctx context.Context, guard auth.Guard[models.User], required auth.AccessScopes[models.Group]) {
	_, _ = guard.RequireScopes(ctx, required)
}
