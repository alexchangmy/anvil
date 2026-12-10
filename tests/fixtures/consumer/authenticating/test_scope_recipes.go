package authenticating

import (
	"testing"

	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/auth/session"
	"github.com/alexchangmy/anvil/model"
	authtest "github.com/alexchangmy/anvil/testkit/auth"
)

func requireOrderInTest(t testing.TB, registry *auth.Registry, api auth.Guard[models.User], issued session.Issued[models.User, model.ID[models.User]], order models.Order) models.User {
	// doc-example:begin test-credential-scope
	scope := authtest.Scope(t, registry,
		auth.Credential{Name: api.Source(), Secret: issued.Secret()},
	)
	user := authtest.Require(t, scope, api)
	// Check resource policy independently; authentication is not authorization.
	if err := ReadOrder.Authorize(scope.Context(), api, order); err != nil {
		t.Fatal(err)
	}
	// doc-example:end test-credential-scope
	return user
}
