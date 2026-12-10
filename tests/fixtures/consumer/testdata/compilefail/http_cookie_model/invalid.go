package invalid

import (
	"anvil.test/consumer/models"
	"context"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
)

type DifferentModel struct{}

var cookie = anvilhttp.DefineCookie("user", anvilhttp.ModelIDCookie[models.User](), anvilhttp.DefaultCookieOptions()).Signed(anvilhttp.CookieSigner{})
var wrong model.ID[DifferentModel]
var _ = cookie.Set(context.Background(), nil, wrong)
