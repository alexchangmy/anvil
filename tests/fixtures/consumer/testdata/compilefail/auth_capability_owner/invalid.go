package invalid

import (
	"anvil.test/consumer/authenticating"
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	http "github.com/alexchangmy/anvil/http"
)

func bad(endpoint authenticating.ProfileDeclaration, binding http.GuardBinding[models.User], capability auth.Capability[models.Group]) {
	_ = http.Authenticated(endpoint, binding, http.AllOf(http.Holds(capability)))
}
