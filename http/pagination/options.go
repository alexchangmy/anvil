package pagination

import anvilhttp "github.com/alexchangmy/anvil/http"

// Configure applies endpoint options to a copy of the pagination transport.
func Configure[P, F, W, Page, Response any](endpoint pageEndpoint[P, F, W, Page, Response], options ...anvilhttp.EndpointOption) pageEndpoint[P, F, W, Page, Response] {
	endpoint.transport = anvilhttp.ConfigureEndpoint(endpoint.transport, options...)
	return endpoint
}

// ConfigureAuthenticated applies actor options to a copy of the authenticated
// pagination transport.
func ConfigureAuthenticated[P, F, W, A, Page, Response any](endpoint authenticatedPageEndpoint[P, F, W, A, Page, Response], options ...anvilhttp.ActorOption[A]) authenticatedPageEndpoint[P, F, W, A, Page, Response] {
	endpoint.transport = anvilhttp.ConfigureAuthenticated(endpoint.transport, options...)
	return endpoint
}
