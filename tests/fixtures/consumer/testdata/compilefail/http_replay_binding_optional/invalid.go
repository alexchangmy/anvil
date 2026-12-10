package invalid

import (
	h "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/modelbinding"
)

type Actor struct{ ID int }
type Resource struct{ ID int }

var endpoint h.OptionalAuthenticationEndpoint[h.NoPath, h.NoQuery, h.NoBody, Actor, h.NoContent]
var _ = modelbinding.BindAuthenticatedIdempotent[h.NoPath, h.NoQuery, h.NoBody, Actor, Resource, h.NoContent](endpoint, modelbinding.Resolver[h.NoPath, Resource]{})
