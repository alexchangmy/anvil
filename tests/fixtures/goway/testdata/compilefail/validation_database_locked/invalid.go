package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/model"
	databasevalidation "github.com/alexchangmy/anvil/validation/database"
)

var executor database.Executor
var _ = context.Background
var _ model.ID[models.Order]
var _ = databasevalidation.Unique[models.User, string](executor, orm.Lock(models.Users.Query()), models.Users.Email)
