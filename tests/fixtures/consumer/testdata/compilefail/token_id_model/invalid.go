package invalid

import (
	"anvil.test/consumer/authenticating"
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/auth/token"
	"github.com/alexchangmy/anvil/database/orm"
)

func bad(ctx context.Context, tokens *authenticating.UserTokens, user models.User, id token.ID[models.Group]) {
	_, _ = tokens.RevokeID(ctx, orm.IdentityOf(models.Users.Table, models.Users.Key()).ReferenceOf(user), id)
}
