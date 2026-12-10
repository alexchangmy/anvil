package http_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/modelbinding"
	"github.com/alexchangmy/anvil/value"
)

func TestSignedTypedResourceAuthorization(t *testing.T) {
	var loads, parses, lookups atomic.Int32
	registry, guard, _ := authSetup(t, "bearer", &loads)
	transport, err := anvilhttp.NewAuthentication(registry, anvilhttp.BearerCredential("bearer"))
	if err != nil {
		t.Fatal(err)
	}
	signer, now := compositionSigner(t)
	base := anvilhttp.DefineEndpoint(compositionRoute(anvilhttp.Guarded, &parses), anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))
	binding := authBinding(t, transport, guard)
	signed := anvilhttp.SignedAuthenticated(anvilhttp.AuthorizeActor(anvilhttp.Authenticated(base, binding, binding.AnyActor()), func(_ context.Context, _ authAccount, in anvilhttp.Input[compositionPath, anvilhttp.NoQuery, anvilhttp.NoBody]) error {
		if in.Path.Order == 13 {
			return anvilhttp.Forbidden
		}
		return nil
	}), signer)
	resolver := modelbinding.Define(func(_ context.Context, p compositionPath) (value.Optional[compositionOrder], error) {
		lookups.Add(1)
		return value.Set(compositionOrder{ID: p.Order, Owner: 1}), nil
	})
	bound := modelbinding.AuthorizeAuthenticatedResource(modelbinding.BindAuthenticated(anvilhttp.ForSignedAuthenticatedBinding(signed), resolver), func(_ context.Context, actor authAccount, in compositionInput) error {
		if actor.ID != in.Model.Owner {
			return anvilhttp.Forbidden
		}
		return nil
	})
	if modelbinding.ValidateAuthenticatedEndpoint(modelbinding.AuthorizeAuthenticatedResource(bound, nil)) == nil {
		t.Fatal("nil typed resource authorization accepted")
	}
	handled := 0
	handler, _ := compositionHandler(t, bound.Handle(func(context.Context, authAccount, compositionInput) (anvilhttp.NoContent, error) {
		handled++
		return anvilhttp.NoContent{}, nil
	}))
	for _, tc := range []struct {
		id                       int64
		token                    string
		status, lookups, handled int
	}{{7, "valid", 204, 1, 1}, {7, "other", 403, 1, 0}, {13, "valid", 403, 0, 0}, {7, "invalid", 401, 0, 0}} {
		url, err := signed.URL(t.Context(), compositionOrigin, compositionPath{Order: tc.id}, anvilhttp.NoQuery{}, now.Now().Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
		before, count := lookups.Load(), handled
		response := compositionServe(handler, url, tc.token)
		if response.Code != tc.status || lookups.Load()-before != int32(tc.lookups) || handled-count != tc.handled {
			t.Fatal("signed policy ordering changed", response.Code)
		}
	}
}
