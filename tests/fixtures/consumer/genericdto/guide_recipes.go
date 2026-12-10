package genericdto

import (
	"github.com/alexchangmy/anvil/contract"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

func userEnvelopeResponse(userJSON contract.JSON[UserDTO]) anvilhttp.Response[Envelope[UserDTO]] {
	// doc-example:begin generic-dtos-2
	return anvilhttp.JSONResponse(200, EnvelopeJSON(userJSON))
	// doc-example:end generic-dtos-2
}

// doc-example:begin lookup-contract
// Lookup keeps JSON key and value descriptors separate.
//
//anvil:dto
type Lookup[K comparable, V any] struct {
	Values map[K]V `json:"values"`
}

// doc-example:end lookup-contract

func userLookupContract(userJSON contract.JSON[UserDTO]) contract.JSON[Lookup[string, UserDTO]] {
	// doc-example:begin generic-dtos-3
	descriptor := LookupJSON(
		contract.StringJSON[string](), contract.StringJSONKey[string](), userJSON,
	)
	// doc-example:end generic-dtos-3
	return descriptor
}
