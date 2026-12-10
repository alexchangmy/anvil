package invalid

import (
	"context"

	"anvil.test/consumer/httpdto"
	"anvil.test/consumer/httpkernel"
	"anvil.test/consumer/httpmodels"
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database"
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

var binding = anvilhttp.ForBinding(httpmodels.Show)
var _ = modelbinding.Bind(binding, modelbinding.Resolver[httpkernel.UserPath, models.User]{}).Handle(func(context.Context, modelbinding.Input[httpkernel.UserPath, anvilhttp.NoQuery, anvilhttp.NoBody, models.Order]) (httpdto.UserResponse, error) {
	return httpdto.UserResponse{}, nil
})
