package recovering

import (
	"context"
	"net/netip"

	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/ratelimit"
	"github.com/alexchangmy/anvil/validation"
)

type LinkInput = anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, LinkRequest]

// LinkRoutes deliberately acknowledges requests without returning account/link
// information. The fixture uses exact stored email spelling in its lookup. A
// case-insensitive domain must canonicalize before both quota and lookup.
// Ingress quota is shared across these two routes; recipient quotas belong to
// their separately configured framework requesters.
func LinkRoutes(reset *ResetRequests, verification *VerificationRequests, ingress ratelimit.Limiter[netip.Addr]) (*anvilhttp.Router, error) {
	endpoint := func(id anvilhttp.RouteID, path string) anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, LinkRequest, anvilhttp.NoContent] {
		route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: id, Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath(path))

		idEndpoint := anvilhttp.DefineEndpoint(route, anvilhttp.EmptyQuery(), LinkBody(), anvilhttp.EmptyResponse(204))
		idEndpoint = anvilhttp.ConfigureEndpoint(idEndpoint, anvilhttp.Use(anvilhttp.CredentialRequests(), anvilhttp.CSRF(anvilhttp.CSRFConfig{}), anvilhttp.RateLimitByIP(ingress)))

		return anvilhttp.ValidateBody(idEndpoint, validation.Rules(LinkRequestValidationFields().Email, validation.Email[string]()))
	}
	return anvilhttp.NewRouter(
		endpoint("recovery.request-reset", "/recovery/request-reset").Handle(func(ctx context.Context, input LinkInput) (anvilhttp.NoContent, error) {
			return anvilhttp.NoContent{}, reset.Request(ctx, input.Body.Email)
		}),
		endpoint("recovery.request-verification", "/recovery/request-verification").Handle(func(ctx context.Context, input LinkInput) (anvilhttp.NoContent, error) {
			return anvilhttp.NoContent{}, verification.Request(ctx, input.Body.Email)
		}),
	)
}
