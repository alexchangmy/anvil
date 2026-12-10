package attachments

import "github.com/alexchangmy/anvil/internal/safeerror"

// joinFailures retains attachment diagnostics across cleanup aggregation.
func joinFailures(failures ...error) error {
	return safeerror.Join("attachment operation failed", failures...)
}
