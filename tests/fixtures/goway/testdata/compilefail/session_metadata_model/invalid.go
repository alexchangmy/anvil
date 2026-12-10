package invalid

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/auth/session"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/model"
)

func bad(ctx context.Context, sessions *session.Sessions[user, model.ID[user]]) {
	var info session.Info[models.Order, model.ID[models.Order]]
	rows, _ := sessions.List(ctx, orm.IdentityOf(users, users.Key()).ReferenceOf((user{})))
	info = rows[0]
	_ = info
}

// The service's Identifiable contract is supplied by the ORM declaration.
type user struct{ ID model.ID[user] }

var users = orm.Define("users", func(b orm.Builder[user], m *user) orm.Table[user, model.ID[user]] { return orm.TableOf(b, &m.ID) })

func (u user) AnvilIdentity() (model.Identity, error) {
	return orm.IdentityOf(users, users.Key()).ReferenceOf(u).Identity()
}
