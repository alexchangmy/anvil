package invalid

import (
	"context"

	n "anvil.test/consumer/nestedbindings"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/modelbinding"
)

var endpoint = n.Transport(anvilhttp.Guarded)
var teams anvilhttp.GuardBinding[n.Team]
var secured = anvilhttp.Authenticated(endpoint, teams, teams.AnyActor())
var binding = anvilhttp.ForAuthenticatedBinding(secured)
var resolver = n.Resolve(nil)
var bound = modelbinding.BindAuthenticated(binding, resolver)

var _ = modelbinding.AuthorizeAuthenticatedResource[n.Path, anvilhttp.NoQuery, anvilhttp.NoBody, n.Team, n.Resources, n.Reply](bound, func(context.Context, string, n.Request) error { return nil })
