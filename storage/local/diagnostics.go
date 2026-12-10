package local

import (
	"github.com/alexchangmy/anvil/internal/safeerror"
	"github.com/alexchangmy/anvil/storage"
)

func newFailure(code storage.Code, operation storage.Operation, outcome storage.Outcome, cause error) error {
	failure := storage.Failure(code, operation, outcome, cause)
	return safeerror.Owned(failure.Error(), failure)
}
