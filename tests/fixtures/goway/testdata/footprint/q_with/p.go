package q_with

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database"
)

func F(ctx context.Context, db database.Executor) ([]models.User, error) {
	return orm.All(ctx, db, models.Users.Query().With(models.UserRelations.Orders))
}
