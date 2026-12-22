package authenticating

import (
	"context"

	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

// doc-example:begin capability
var ManageAccount = auth.NewCapability(auth.DefinePermission("account.manage", func(_ context.Context, user models.User) (bool, error) {
	return user.Status == models.StatusActive, nil
}), auth.ScopeWrites)

// ManagedProfile requires the account.manage scope and permission.
func ManagedProfile(endpoint ProfileDeclaration, binding anvilhttp.GuardBinding[models.User]) ProfileEndpoint {
	return anvilhttp.Authenticated(endpoint, binding, anvilhttp.AllOf(anvilhttp.Holds(ManageAccount)))
}

// doc-example:end capability
