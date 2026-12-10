package validationrules

import (
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

// WebsiteInput keeps optional website validation independent of registration.
//
//anvil:dto
type WebsiteInput struct {
	Website value.Optional[string] `json:"website,omitzero"`
}

// WebsiteRules accepts omission and validates a supplied URL.
func WebsiteRules() validation.Rule[WebsiteInput] {
	return validation.Rules(WebsiteInputValidationFields().Website, validation.Optional(validation.URL[string]()))
}
