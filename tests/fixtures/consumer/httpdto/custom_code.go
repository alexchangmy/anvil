package httpdto

import (
	"anvil.test/consumer/httpquery"
	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/value"
)

//anvil:dto
type TrackingResponse struct {
	Code    httpquery.TrackingCode                                 `json:"code"`
	History []httpquery.TrackingCode                               `json:"history,omitempty"`
	Next    value.Optional[value.Nullable[httpquery.TrackingCode]] `json:"next,omitzero"`
}

var TrackingContract = TrackingResponseJSON()

func TrackingContractDescription() {
	_ = TrackingContract.Validate()
}

// TrackingValueJSON exposes the same native value contract for a scalar endpoint.
func TrackingValueJSON() contract.JSON[httpquery.TrackingCode] {
	return httpquery.TrackingCode("").JSONContract()
}
