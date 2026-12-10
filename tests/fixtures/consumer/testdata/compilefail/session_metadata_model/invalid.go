package invalid

import (
	"anvil.test/consumer/authenticating"
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/auth/session"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/model"
)

func bad(ctx context.Context, sessions *authenticating.UserSessions) {
	var info session.Info[models.Group, model.ID[models.Group]]
	rows, _ := sessions.List(ctx, orm.IdentityOf(models.Users.Table, models.Users.Key()).ReferenceOf((models.User{})))
	info = rows[0]
	_ = info
}
