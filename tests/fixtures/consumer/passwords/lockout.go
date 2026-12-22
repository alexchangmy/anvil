package passwords

import (
	"context"
	"net/http"

	"anvil.test/consumer/limiting"
	"github.com/alexchangmy/anvil/auth/lockout"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/keyspace"
	"github.com/alexchangmy/anvil/ratelimit"
)

// PasswordAttempts is shared across kernels using this account provider. The
// same submitted, canonical email reaches lockout and the account lookup. A
// tenant-aware application would declare a concrete tenant+email key instead.
// Client-aware limits count failures per (email, trusted client IP) under an
// account-wide ceiling, so one source cannot lock a victim out. DefaultLimits
// leaves the per-address ceiling off.
var PasswordAttempts = lockout.DefineLogin("password.accounts", keyspace.StringKeys[string](), lockout.DefaultLimits())

func ProtectLogin(login *Login, store *lockout.Store) (*Login, error) {
	throttle, err := PasswordAttempts.Bind(store)
	if err != nil {
		return nil, err
	}
	return login.WithLockout(throttle)
}

// ClearPasswordFailures clears the account ceiling and the failures of the
// client making this request; other clients' windows expire on their own.
func ClearPasswordFailures(ctx context.Context, throttle lockout.Throttle[string], email string) (bool, error) {
	return throttle.Reset(ctx, email)
}

type LoginInput = anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, LoginRequest]

// VerifyRoute is a consumer transport acceptance fixture, not a complete login
// application. It verifies a password and returns no credential. Real issuance
// consumes the typed result only after Authenticate succeeds, using TokenResponse
// or BrowserSessions for transport. Network throttling reuses the existing API.
// A standalone router has no Anvil server boundary, so TrustedProxy (with no
// trusted networks) records the peer IP used by the IP quota and lockout.
func VerifyRoute(login *Login, limits *ratelimit.Store) (http.Handler, error) {
	middleware, err := limiting.LoginMiddleware(limits)
	if err != nil {
		return nil, err
	}

	passwordVerifyRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "password.verify", Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/verify"))
	endpoint := anvilhttp.DefineEndpoint(passwordVerifyRoute,
		anvilhttp.EmptyQuery(), LoginBody(), anvilhttp.EmptyResponse(204))
	endpoint = anvilhttp.ConfigureEndpoint(endpoint, anvilhttp.Use(anvilhttp.TrustedProxy(anvilhttp.TrustedProxyConfig{}), middleware))

	return anvilhttp.NewRouter(endpoint.Handle(func(ctx context.Context, in LoginInput) (anvilhttp.NoContent, error) {
		_, err := Authenticate(ctx, login, in.Body)
		return anvilhttp.NoContent{}, err
	}))
}
