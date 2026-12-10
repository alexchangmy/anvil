package compilefail

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	h "github.com/alexchangmy/anvil/http"
)

var route h.Route[h.NoPath]
var binding h.GuardBinding[models.User]
var _ = h.RouteAuthenticated(route, binding, h.AllOf(h.Permissions(auth.Permission[models.Order]{})))
