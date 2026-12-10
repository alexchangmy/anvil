package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	authtest "github.com/alexchangmy/anvil/testkit/auth"
	"testing"
)

func invalid(t *testing.T, scope *auth.Scope, guard auth.Guard[models.Order]) {
	_ = authtest.Require[models.User](t, scope, guard)
}
