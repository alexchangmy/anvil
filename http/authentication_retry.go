package http

import (
	"time"

	"github.com/alexchangmy/anvil/auth/lockout"
	"github.com/alexchangmy/anvil/fault"
	"github.com/alexchangmy/anvil/internal/callback"
	"github.com/alexchangmy/anvil/internal/safeerror"
)

// authenticationRetryAfter snapshots only the framework's bounded lockout
// duration. Arbitrary error-chain methods still run in an owned callback.
func authenticationRetryAfter(err error) (time.Duration, error) {
	var retry time.Duration
	failure := callback.Isolated("HTTP lockout retry classification", func() error {
		rejected, found, complete := transportErrorAs[*lockout.Rejection](err)
		if !complete {
			return safeerror.NewFault(fault.Invalid, "HTTP lockout retry classification exceeded traversal bounds")
		}
		if found {
			value := rejected.RetryAfter()
			if value > 0 && value <= lockout.MaxDuration {
				retry = value
			}
		}
		return nil
	})
	if failure != nil {
		return 0, failure
	}
	return retry, nil
}
