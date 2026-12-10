package pagination

import (
	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/fault"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/internal/errorgraph"
	"github.com/alexchangmy/anvil/internal/safeerror"
	"github.com/alexchangmy/anvil/value"
)

// CursorEndpoint preserves source owner M separately from public DTO T.
type CursorEndpoint[P, F, M, T any] = pageEndpoint[P, F, orm.CursorRequest[M], CursorResult[M, T], CursorResponse[T]]

// DefineCursor declares pagination over model or projection M. Supply M explicitly;
// the route, generated filters and item descriptor infer the other concrete types.
// Query execution still validates each token's query scope and authorization must
// run for every request. Tokens are positions, not signed/encrypted credentials.
func DefineCursor[M, P, F, T any](route anvilhttp.Route[P], filters anvilhttp.Query[F], item contract.JSON[T], config CursorConfig, options ...anvilhttp.EndpointOption) CursorEndpoint[P, F, M, T] {
	if err := config.Validate(); err != nil {
		return CursorEndpoint[P, F, M, T]{pageCore: pageCore{err: err}}
	}
	validate := func(page orm.CursorRequest[M]) error {
		if err := page.Validate(); err != nil {
			return err
		}
		if page.Size > config.MaximumSize {
			return safeerror.NewFault(fault.Invalid, "page size exceeds endpoint maximum")
		}
		return nil
	}
	result := newPageEndpoint(route, cursorParameters[F, M](filters, config), cursorRules[F, M](config), CursorJSON(item), config.Links, validate, cursorResponse[P, F, M, T])
	result.classify = func(err error) error {
		if errorgraph.Has[*orm.CursorInputError](err) {
			return anvilhttp.BadRequest.WithCause(err)
		}
		return err
	}
	return Configure(result, options...)
}
func cursorResponse[P, F, M, T any](in CursorRequest[P, F, M], page CursorResult[M, T], build func(orm.CursorRequest[M]) (string, error)) (CursorResponse[T], error) {
	if !page.defined || page.size != in.Page.Size {
		return CursorResponse[T]{}, safeerror.NewFault(fault.Invalid, "cursor result does not match its HTTP request")
	}
	var links Links
	if page.next.IsSet() {
		location, err := build(orm.CursorRequest[M]{Size: page.size, After: page.next})
		if err != nil {
			return CursorResponse[T]{}, err
		}
		links.Next = value.Of(location)
	}
	if page.previous.IsSet() {
		location, err := build(orm.CursorRequest[M]{Size: page.size, Before: page.previous})
		if err != nil {
			return CursorResponse[T]{}, err
		}
		links.Previous = value.Of(location)
	}
	return CursorResponse[T]{Data: pageItems(page.items), Meta: CursorMeta{Size: page.size}, Links: links}, nil
}
