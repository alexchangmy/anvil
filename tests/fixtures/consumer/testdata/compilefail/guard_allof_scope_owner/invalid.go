package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	http "github.com/alexchangmy/anvil/http"
)

func invalid(scopes auth.AccessScopes[models.Group]) {
	_ = http.AllOf[models.User](http.Scopes(scopes))
}
