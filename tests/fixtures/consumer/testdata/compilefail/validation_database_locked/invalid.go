package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/modelvalidation"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/model"
	databasevalidation "github.com/alexchangmy/anvil/validation/database"
)

var executor database.Executor
var _ = context.Background
var _ model.ID[models.Order]
var _ = databasevalidation.Unique[models.User, string](executor, orm.Lock(modelvalidation.Users.Query()), modelvalidation.Users.Email)
