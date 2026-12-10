package clientcontracts

import (
	"context"

	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/value"
)

// HeaderSequence is deliberately used only by headers, including in projections.
type HeaderSequence int64

type HeaderInput struct {
	Query    value.Optional[string]
	Version  string
	Sequence value.Optional[HeaderSequence]
}

var InspectHeaders = func() anvilhttp.Endpoint[anvilhttp.NoPath, HeaderInput, anvilhttp.NoBody, anvilhttp.NoContent] {
	headersInspectRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "headers.inspect", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/headers"))
	return anvilhttp.DefineEndpoint(
		headersInspectRoute,
		anvilhttp.DefineQuery(
			anvilhttp.OptionalQueryParam("q", anvilhttp.StringQuery[string](), func(q *HeaderInput) *value.Optional[string] { return &q.Query }),
			anvilhttp.HeaderParam("X-App-Version", anvilhttp.StringQuery[string](), func(q *HeaderInput) *string { return &q.Version }),
			anvilhttp.OptionalHeaderParam("X-Sequence", anvilhttp.IntegerQuery[HeaderSequence](), func(q *HeaderInput) *value.Optional[HeaderSequence] { return &q.Sequence }),
		), anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204),
	)
}()

func handleInspectHeaders(context.Context, anvilhttp.Input[anvilhttp.NoPath, HeaderInput, anvilhttp.NoBody]) (anvilhttp.NoContent, error) {
	return anvilhttp.NoContent{}, nil
}
