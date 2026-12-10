package querycore

import (
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/internal/safeerror"
)

// DatabaseFailure snapshots known framework operation and code text. Public
// database.NewError remains untrusted; only internal query owners use this helper.
func DatabaseFailure(operation string, code database.Code) error {
	failure := database.NewError(operation, code)
	return safeerror.Owned(failure.Error(), failure)
}
