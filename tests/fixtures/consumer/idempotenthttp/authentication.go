package idempotenthttp

import (
	"anvil.test/consumer/internal/authfixture"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/http"
)

// Actor remains the concrete shared fixture identity outside public wire DTOs.
type Actor = authfixture.Actor

// Authentication uses the shared loopback credentials, never deployment secrets.
func Authentication() (*http.Authentication, auth.Guard[Actor], error) {
	return authfixture.Authentication()
}
