package invalid

import (
	"anvil.test/consumer/authenticating"
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	http "github.com/alexchangmy/anvil/http"
)

var _ = http.AllOf(http.Permissions[models.User](auth.DefineAccessScope[models.User]("accounts.view")))
