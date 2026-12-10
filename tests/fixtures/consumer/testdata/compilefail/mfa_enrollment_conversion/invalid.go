package invalid

import (
	"anvil.test/consumer/multifactor"
	"anvil.test/consumer/recovering"
	"github.com/alexchangmy/anvil/auth/mfa"
)

func wrong(id mfa.EnrollmentID[recovering.Member]) mfa.EnrollmentID[multifactor.Account] {
	return mfa.EnrollmentID[multifactor.Account](id)
}
