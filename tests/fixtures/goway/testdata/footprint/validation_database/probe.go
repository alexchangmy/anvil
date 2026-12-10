package validation_database

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/validation"
	dbvalidation "github.com/alexchangmy/anvil/validation/database"
)

func Rules(db database.Executor) (validation.Rule[string], validation.Rule[[]string]) {
	current := validation.NewSlot[model.ID[models.User]]()
	one := validation.All(dbvalidation.Unique(db, models.Users.Query(), models.Users.Email), dbvalidation.Exists(db, models.Users.Query(), models.Users.Nickname), dbvalidation.UniqueIgnoring(db, models.Users.Query(), models.Users.Email, models.Users.ID, current))
	scoped := dbvalidation.Scoped(db, func(context.Context) (orm.Query[models.User], error) { return models.Users.Query(), nil }, models.Users.Email)
	many := validation.All(dbvalidation.ExistsAll(db, models.Users.Query(), models.Users.Email), dbvalidation.UniqueAll(db, models.Users.Query(), models.Users.Email), validation.ExistsAll[[]string](scoped))
	return one, many
}
