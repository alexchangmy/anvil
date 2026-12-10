package invalid

import (
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/auth"
)

func bad(ctx context.Context, g auth.Guard[models.User]) {
	var group models.Group
	group, _ = g.Require(ctx)
	_ = group
}
