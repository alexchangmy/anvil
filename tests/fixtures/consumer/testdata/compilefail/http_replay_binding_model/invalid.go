package invalid

import (
	h "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/modelbinding"
)

type Actor struct{ ID int }
type Resource struct{ ID int }

var endpoint h.IdempotentEndpoint[h.NoPath, h.NoQuery, h.NoBody, h.NoContent]
var _ = modelbinding.BindIdempotent[h.NoPath, h.NoQuery, h.NoBody, Resource, h.NoContent](endpoint, modelbinding.Resolver[h.NoPath, Actor]{})
