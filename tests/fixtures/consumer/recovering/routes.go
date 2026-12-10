package recovering

import (
	"context"

	anvilhttp "github.com/alexchangmy/anvil/http"
)

type ResetInput = anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, ResetRequest]
type VerificationInput = anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, VerificationRequest]

// CompletionRoutes accepts tokens only in JSON bodies. The browser opens a
// normal page first and explicitly submits the form; scanners/prefetch GETs do
// not consume a link. Neither completion operation creates a login credential.
// Domain password policy and transactional invalidation live in the reset binding.
func CompletionRoutes(reset *Reset, verification *Verification) (*anvilhttp.Router, error) {
	route := func(id anvilhttp.RouteID, path string) anvilhttp.Route[anvilhttp.NoPath] {
		return anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: id, Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath(path))
	}

	changeEndpointRoute := route("recovery.reset", "/recovery/reset")
	changeEndpoint := anvilhttp.DefineEndpoint(changeEndpointRoute, anvilhttp.EmptyQuery(), ResetBody(), anvilhttp.EmptyResponse(204))

	change := anvilhttp.ConfigureEndpoint(changeEndpoint, anvilhttp.Use(anvilhttp.CredentialRequests(), anvilhttp.CSRF(anvilhttp.CSRFConfig{}))).Handle(func(ctx context.Context, input ResetInput) (anvilhttp.NoContent, error) {
		_, err := reset.Complete(ctx, input.Body.Token, input.Body.Password)
		return anvilhttp.NoContent{}, err
	})

	verifyEndpointRoute := route("recovery.verify", "/recovery/verify")
	verifyEndpoint := anvilhttp.DefineEndpoint(verifyEndpointRoute, anvilhttp.EmptyQuery(), VerificationBody(), anvilhttp.EmptyResponse(204))

	verify := anvilhttp.ConfigureEndpoint(verifyEndpoint, anvilhttp.Use(anvilhttp.CredentialRequests(), anvilhttp.CSRF(anvilhttp.CSRFConfig{}))).Handle(func(ctx context.Context, input VerificationInput) (anvilhttp.NoContent, error) {
		_, err := verification.Complete(ctx, input.Body.Token)
		return anvilhttp.NoContent{}, err
	})

	return anvilhttp.NewRouter(change, verify)
}
