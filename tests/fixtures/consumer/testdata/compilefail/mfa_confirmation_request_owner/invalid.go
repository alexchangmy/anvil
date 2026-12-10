package invalid

import (
	"anvil.test/consumer/multifactor"
	"anvil.test/consumer/recovering"
	"github.com/alexchangmy/anvil/auth/mfa"
)

func wrong(id mfa.EnrollmentID[recovering.Member]) {
	_ = multifactor.ConfirmationRequest{EnrollmentID: id}
}
