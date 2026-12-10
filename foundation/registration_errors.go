package foundation

import (
	"github.com/alexchangmy/anvil/fault"
	"github.com/alexchangmy/anvil/internal/safeerror"
)

func registrationFailure(code fault.Code, message string) error {
	return safeerror.NewFault(code, message)
}
