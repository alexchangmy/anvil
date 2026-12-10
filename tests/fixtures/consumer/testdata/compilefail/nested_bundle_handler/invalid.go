package invalid

import (
	"context"

	n "anvil.test/consumer/nestedbindings"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/modelbinding"
)

var endpoint = n.Transport(anvilhttp.Public)
var binding = anvilhttp.ForBinding(endpoint)
var resolver = n.Resolve(nil)

var _ = modelbinding.Bind(binding, resolver).Handle(func(context.Context, modelbinding.Input[n.Path, anvilhttp.NoQuery, anvilhttp.NoBody, n.Project]) (n.Reply, error) {
	return n.Reply{}, nil
})
