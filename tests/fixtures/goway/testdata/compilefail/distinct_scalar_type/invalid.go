package distinct_scalar_type

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/rows"
	"github.com/alexchangmy/anvil/model"
)

var _ rows.Query[models.User, model.ID[models.User]] = rows.Distinct(rows.SelectValue(models.Users.Query(), models.Users.Email))
