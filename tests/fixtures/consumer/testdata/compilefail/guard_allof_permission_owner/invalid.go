package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	http "github.com/alexchangmy/anvil/http"
)

func invalid(permission auth.Permission[models.Group]) {
	_ = http.AllOf[models.User](http.Permissions(permission))
}
