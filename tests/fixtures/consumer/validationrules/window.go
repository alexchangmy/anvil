package validationrules

import (
	"github.com/alexchangmy/anvil/temporal"
	"github.com/alexchangmy/anvil/validation"
)

// doc-example:begin window-input

//anvil:dto
type AvailabilityWindow struct {
	Start temporal.DateTime `json:"start"`
	End   temporal.DateTime `json:"end"`
}

// doc-example:end window-input

func WindowRules() validation.Rule[AvailabilityWindow] {
	// doc-example:begin compare-window-fields
	fields := AvailabilityWindowValidationFields()
	return validation.BeforeField(fields.Start, fields.End)
	// doc-example:end compare-window-fields
}
