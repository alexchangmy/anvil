package cli

import "github.com/alexchangmy/anvil/internal/safeerror"

func ownedUsage(message string) error {
	return safeerror.Owned(message, Usage(message))
}
