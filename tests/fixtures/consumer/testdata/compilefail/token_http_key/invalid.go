package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth/token"
	"github.com/alexchangmy/anvil/clock"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
)

var wrong anvilhttp.Response[token.Issued[models.User, string]] = anvilhttp.TokenResponse[models.User, model.ID[models.User]](200, clock.System{})
