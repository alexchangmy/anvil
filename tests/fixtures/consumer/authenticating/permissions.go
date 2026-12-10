package authenticating

import (
	"context"

	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

// ViewAccount is a current model capability. A real domain may query its typed
// role relations in this callback; it never trusts a token claim as a live role.
// doc-example:begin declare-permission
var ViewAccount = auth.DefinePermission("accounts.view", func(_ context.Context, user models.User) (bool, error) {
	return user.Status == models.StatusActive, nil
})

// doc-example:end declare-permission

func CheckAccountPermission(ctx context.Context, guard auth.Guard[models.User]) error {
	return ViewAccount.Authorize(ctx, guard)
}

// doc-example:begin configure-permission
func PermissionProfile(endpoint ProfileDeclaration, binding anvilhttp.GuardBinding[models.User]) ProfileEndpoint {
	return anvilhttp.Authenticated(endpoint, binding, anvilhttp.AllOf(anvilhttp.Permissions(ViewAccount)))
}

// doc-example:end configure-permission
