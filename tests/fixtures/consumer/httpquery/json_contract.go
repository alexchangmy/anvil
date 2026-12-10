package httpquery

import "github.com/alexchangmy/anvil/contract"

// JSONContract lets generated DTOs discover TrackingCode's declared wire shape.
// TrackingScalar already owns the URL metadata; native methods own validation.
// doc-example:begin tracking-json
func (TrackingCode) JSONContract() contract.JSON[TrackingCode] {
	return contract.ScalarJSON(TrackingScalar)
}

// doc-example:end tracking-json
