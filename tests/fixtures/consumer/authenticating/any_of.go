package authenticating

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

// EditorialProfile pairs each credential scope set with its current permission.
// Both permission declarations must belong to the endpoint's guard registry.
// doc-example:begin editorial-alternatives
func EditorialProfile(endpoint ProfileDeclaration, binding anvilhttp.GuardBinding[models.User], writeScopes, approveScopes auth.AccessScopes[models.User], write, approve auth.Permission[models.User]) ProfileEndpoint {
	return anvilhttp.Authenticated(endpoint, binding, anvilhttp.AnyOf(
		anvilhttp.AllOf(anvilhttp.Scopes(writeScopes), anvilhttp.Permissions(write)),
		anvilhttp.AllOf(anvilhttp.Scopes(approveScopes), anvilhttp.Permissions(approve)),
	))
}

// doc-example:end editorial-alternatives

// Existing exact function values can preserve their old signature with a wrapper.
var ExactScopeOption func(auth.AccessScopes[models.User]) anvilhttp.RequirementOption[models.User] = func(required auth.AccessScopes[models.User]) anvilhttp.RequirementOption[models.User] {
	return anvilhttp.Scopes(required)
}
