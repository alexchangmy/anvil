package invalid

import (
	"anvil.test/consumer/multifactor"
	"anvil.test/consumer/recovering"
	"context"
	"github.com/alexchangmy/anvil/auth/mfa"
)

func wrong(ctx context.Context, factors *multifactor.Factors, password multifactor.PasswordResult, id mfa.EnrollmentID[recovering.Member], code mfa.TOTPCode) {
	_, _ = factors.Confirm(ctx, password, id, code)
}
