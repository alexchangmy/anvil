// Package clidiag captures framework command diagnostics without granting
// application-provided cli.Usage text diagnostic ownership.
package clidiag

import (
	"github.com/alexchangmy/anvil/cli"
	"github.com/alexchangmy/anvil/internal/safeerror"
)

// Usage accepts only diagnostic text produced at a framework construction site.
func Usage(message string) error {
	return safeerror.Owned(message, cli.Usage(message))
}
