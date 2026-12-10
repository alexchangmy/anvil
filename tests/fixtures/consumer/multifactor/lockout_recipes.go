package multifactor

import (
	"context"

	"github.com/alexchangmy/anvil/auth/lockout"
	"github.com/alexchangmy/anvil/auth/mfa"
	"github.com/alexchangmy/anvil/model"
)

func throttleFactorCheck(ctx context.Context, throttle lockout.Throttle[model.ID[Account]], key model.ID[Account], submittedCode mfa.TOTPCode, verifyFactor func(context.Context, mfa.TOTPCode) (bool, error)) (bool, error) {
	// doc-example:begin throttle-factor-check
	// Only a true result with no error may grant authority or issue credentials.
	return throttle.Run(ctx, key, func(op context.Context) (bool, error) {
		return verifyFactor(op, submittedCode)
	})
	// doc-example:end throttle-factor-check
}
