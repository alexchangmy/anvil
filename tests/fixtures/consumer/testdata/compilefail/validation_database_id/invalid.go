package invalid

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/modelvalidation"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/validation"
	databasevalidation "github.com/alexchangmy/anvil/validation/database"
)

var executor database.Executor
var _ = context.Background
var _ model.ID[models.Order]
var _ = validation.Check(databasevalidation.Exists(executor, modelvalidation.Users.Query(), modelvalidation.Users.ID), context.Background(), model.ID[models.Order]{}, validation.DefaultLimits())
