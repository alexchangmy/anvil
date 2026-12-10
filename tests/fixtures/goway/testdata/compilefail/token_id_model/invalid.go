package invalid

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/auth/token"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/model"
)

func bad(ctx context.Context, tokens *token.Tokens[user, model.ID[user]], user user, id token.ID[models.Order]) {
	_, _ = tokens.RevokeID(ctx, orm.IdentityOf(users, users.Key()).ReferenceOf(user), id)
}

// The service's Identifiable contract is supplied by the ORM declaration.
type user struct{ ID model.ID[user] }

var users = orm.Define("users", func(b orm.Builder[user], m *user) orm.Table[user, model.ID[user]] { return orm.TableOf(b, &m.ID) })

func (u user) AnvilIdentity() (model.Identity, error) {
	return orm.IdentityOf(users, users.Key()).ReferenceOf(u).Identity()
}
