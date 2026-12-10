package invalid

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/validation"
	databasevalidation "github.com/alexchangmy/anvil/validation/database"
)

var executor database.Executor
var _ = context.Background
var _ model.ID[models.Order]
var _ = validation.Check(databasevalidation.Exists(executor, models.Users.Query(), models.Users.ID), context.Background(), model.ID[models.Order]{}, validation.DefaultLimits())
