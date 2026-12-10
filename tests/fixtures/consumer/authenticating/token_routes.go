package authenticating

import (
	"context"

	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/clock"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
)

type RefreshInput = anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.RefreshTokenRequest]

// TokenRoutes demonstrates verified login, refresh and one-model hydration.
// verify is the trusted credential verifier; submitted identity is never proof.
// The response descriptor owns disclosure, TLS, cache and generated wire contracts.
// doc-example:begin native-token-delivery
func TokenRoutes(tokens *UserTokens, clock clock.Clock, verify func(context.Context) (auth.Proof[models.User, model.ID[models.User]], error), scopes auth.AccessScopes[models.User]) (*anvilhttp.Router, error) {
	guard := tokens.Guard()
	registry, err := auth.NewRegistry(auth.DefaultConfig(), guard.Registration())
	if err != nil {
		return nil, err
	}
	transport, err := anvilhttp.NewAuthentication(registry, anvilhttp.BearerCredential(guard.Source()))
	if err != nil {
		return nil, err
	}
	binding, err := anvilhttp.BindGuard(transport, guard)
	if err != nil {
		return nil, err
	}
	route := func(id anvilhttp.RouteID, method anvilhttp.Method, path string, access anvilhttp.Access) anvilhttp.Route[anvilhttp.NoPath] {
		return anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: id, Method: method, Access: access}, anvilhttp.StaticPath(path))
	}
	response := anvilhttp.TokenResponse[models.User, model.ID[models.User]](200, clock)

	loginRoute := route("api.login", anvilhttp.POST, "/login", anvilhttp.Public)

	login := anvilhttp.DefineEndpoint(loginRoute,
		anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), response).Handle(func(ctx context.Context, _ anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (IssuedUserToken, error) {
		proof, err := verify(ctx)
		if err != nil {
			return IssuedUserToken{}, err
		}
		return StartVerifiedToken(ctx, tokens, proof, "API client", true, scopes)
	})

	refreshRoute := route("api.refresh", anvilhttp.POST, "/refresh", anvilhttp.Public)

	refresh := anvilhttp.DefineEndpoint(refreshRoute,
		anvilhttp.EmptyQuery(), anvilhttp.RefreshTokenBody(), response).Handle(func(ctx context.Context, input anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.RefreshTokenRequest]) (IssuedUserToken, error) {
		return RefreshFromBody(ctx, tokens, input.Body)
	})
	profileEndpointRoute := route("api.profile", anvilhttp.GET, "/profile", anvilhttp.Guarded)
	profileEndpoint := anvilhttp.DefineEndpoint(
		profileEndpointRoute,
		anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))

	guardProfile := anvilhttp.Authenticated(profileEndpoint, binding, anvilhttp.AllOf(anvilhttp.Scopes(scopes)))

	profile := guardProfile.Handle(func(ctx context.Context, user models.User, _ anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (anvilhttp.NoContent, error) {
		// user is the concrete model; code that has only ctx gets it again from guard.Require(ctx).
		return anvilhttp.NoContent{}, nil
	})

	return anvilhttp.NewRouter(login, refresh, profile)
}

// doc-example:end native-token-delivery

// doc-example:begin refresh-from-body
func RefreshFromBody(ctx context.Context, tokens *UserTokens, request anvilhttp.RefreshTokenRequest) (IssuedUserToken, error) {
	return tokens.Refresh(ctx, request.RefreshToken.Secret())
}

// doc-example:end refresh-from-body
