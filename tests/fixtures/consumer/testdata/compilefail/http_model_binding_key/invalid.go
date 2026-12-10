package invalid

import (
	"anvil.test/consumer/httpdto"
	"anvil.test/consumer/httpkernel"
	"anvil.test/consumer/httpmodels"
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/modelbinding"
	"github.com/alexchangmy/anvil/model"
)

var _ context.Context
var _ httpdto.UserResponse
var _ database.Executor
var _ model.ID[models.User]
var _ httpkernel.UserPath
var _ anvilhttp.NoQuery
var _ = httpmodels.Show

var _ = modelbinding.ByKey[httpkernel.UserPath, models.User, model.ID[models.User]](database.Executor(nil), orm.Keyed(models.Users.Query(), models.Users.Key()), func(httpkernel.UserPath) model.ID[models.Order] { return model.ID[models.Order]{} })
