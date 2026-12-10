package invalid

import (
	"anvil.test/consumer/multifactor"
	"context"
	"github.com/alexchangmy/anvil/auth/mfa"
)

func wrong(ctx context.Context, factors *multifactor.Factors, password multifactor.PasswordResult, id mfa.EnrollmentID[multifactor.Account], code mfa.RecoveryCode) {
	_, _ = factors.Confirm(ctx, password, id, code)
}
