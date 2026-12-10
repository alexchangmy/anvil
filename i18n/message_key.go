package i18n

import (
	"github.com/alexchangmy/anvil/fault"
	"github.com/alexchangmy/anvil/internal/identifier"
	"github.com/alexchangmy/anvil/internal/safeerror"
)

// MessageKey identifies a UI message independently of its locale. Generated
// message declarations and feature labels share this identity; a cast is an
// explicit dynamic-key boundary and does not prove catalog membership.
type MessageKey string

// Validate checks that the message key is a semantic identifier.
func (k MessageKey) Validate() error {
	if !identifier.Semantic(string(k)) {
		return safeerror.NewFault(fault.Invalid, "invalid message key")
	}
	return nil
}
