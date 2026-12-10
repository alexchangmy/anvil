package httpquery

import (
	"github.com/alexchangmy/anvil/contract"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

// Priority retains its source identity in generated path/query and DTO metadata.
// doc-example:begin priority-source-types
type Priority uint8

//anvil:path pattern=/priorities/{priority}
type PriorityPath struct{ Priority Priority }

//anvil:query
type PriorityQuery struct{ Priority Priority }

//anvil:dto
type PriorityResponse struct{ Priority Priority }

// doc-example:end priority-source-types

// PriorityCodec shows the generator's same-value source declaration boundary.
func PriorityCodec() anvilhttp.PathCodec[Priority] {
	return anvilhttp.URLType(contract.TypeID("anvil.test/consumer/httpquery.Priority"), anvilhttp.IntegerPath[Priority]())
}
