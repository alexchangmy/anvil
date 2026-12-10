package httpquery

import (
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/value"
)

// doc-example:begin model-generation-1

// RequestParameters keeps URL inputs and application headers in one typed input.
//
//anvil:query
type RequestParameters struct {
	Search     value.Optional[string] `query:"q"`
	AppVersion string                 `header:"X-App-Version"`
	DeviceID   value.Optional[string] `header:"X-Device-ID"`
}

// doc-example:end model-generation-1

//anvil:dto http=response
type RequestHeadersResponse struct {
	Search     value.Optional[string] `json:"search,omitzero"`
	AppVersion string                 `json:"app_version"`
	DeviceID   value.Optional[string] `json:"device_id,omitzero"`
}

func RequestHeadersEndpoint() anvilhttp.Endpoint[anvilhttp.NoPath, RequestParameters, anvilhttp.NoBody, RequestHeadersResponse] {
	route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{
		ID: "headers.inspect", Method: anvilhttp.GET, Access: anvilhttp.Public,
	}, anvilhttp.StaticPath("/headers"))
	return anvilhttp.DefineEndpoint(route, RequestParametersDescriptor(), anvilhttp.EmptyBody(), RequestHeadersResponseResponse(200))
}
