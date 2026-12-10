package multifactor

import (
	"github.com/alexchangmy/anvil/application"
	"github.com/alexchangmy/anvil/cli"
)

// RotationCommand declares the operator command for this application's MFA binding.
func RotationCommand(factors *Factors) (cli.Declaration, error) {
	return application.MFACommand(factors)
}
