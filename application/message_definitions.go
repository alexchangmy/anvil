package application

import (
	"slices"

	"github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/pagination"
	"github.com/alexchangmy/anvil/i18n"
	"github.com/alexchangmy/anvil/validation"
)

// MessageDefinitions returns the framework message definitions a configured
// application's catalog registers: validation rules, HTTP errors and input
// decoding, and pagination labels. An application that builds its own catalog
// declares them beside its own messages, so later framework additions reach it
// as well. The result is owned by the caller.
func MessageDefinitions() []i18n.MessageDefinition {
	return slices.Concat(validation.MessageDefinitions(), http.MessageDefinitions(), pagination.MessageDefinitions())
}
