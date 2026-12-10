package teamworkflow

import (
	"anvil.test/consumer/internal/authfixture"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

// Actor reuses the shared loopback identity without coupling application fixtures.
type Actor = authfixture.Actor

// captureGuard binds the fixture's loopback authentication to the capture viewer gate.
func captureGuard() (anvilhttp.GuardBinding[Actor], error) {
	transport, guard, err := authfixture.Authentication(ReadCaptures.Registration())
	if err != nil {
		return anvilhttp.GuardBinding[Actor]{}, err
	}
	return anvilhttp.BindGuard(transport, guard)
}
