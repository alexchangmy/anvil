package modelbinding

import (
	"context"

	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/fault"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/idempotency"
	"github.com/alexchangmy/anvil/internal/safeerror"
)

// IdempotentEndpoint resolves and authorizes the resource on every request, then
// supplies the same concrete model and request to a transaction-bound callback.
type IdempotentEndpoint[P, Q, B, M, R any] struct {
	resolver      Resolver[P, M]
	authorization *func(context.Context, Input[P, Q, B, M]) error
	transport     anvilhttp.IdempotentEndpoint[P, Q, B, R]
}

// BindIdempotent attaches a typed model resolver to an idempotent endpoint.
func BindIdempotent[P, Q, B, M, R any](endpoint anvilhttp.IdempotentEndpoint[P, Q, B, R], resolver Resolver[P, M]) IdempotentEndpoint[P, Q, B, M, R] {
	return IdempotentEndpoint[P, Q, B, M, R]{transport: endpoint, resolver: resolver}
}

// AuthorizeIdempotentResource returns an endpoint with resource authorization before
// idempotent execution or replay.
func AuthorizeIdempotentResource[P, Q, B, M, R any](endpoint IdempotentEndpoint[P, Q, B, M, R], authorize func(context.Context, Input[P, Q, B, M]) error) IdempotentEndpoint[P, Q, B, M, R] {
	endpoint.authorization = &authorize
	return endpoint
}

// ValidateIdempotentEndpoint checks resource authorization, idempotency and model
// resolver declarations.
func ValidateIdempotentEndpoint[P, Q, B, M, R any](e IdempotentEndpoint[P, Q, B, M, R]) error {
	if e.authorization != nil && *e.authorization == nil {
		return safeerror.NewFault(fault.Invalid, "resource authorization callback is missing")
	}
	if err := validateEndpointDeclaration(func() error { return anvilhttp.ValidateIdempotent(e.transport) }); err != nil {
		return err
	}
	return ValidateResolver(e.resolver)
}

// DescribeIdempotentEndpoint validates the model-binding declaration and returns
// idempotency metadata.
func DescribeIdempotentEndpoint[P, Q, B, M, R any](e IdempotentEndpoint[P, Q, B, M, R]) (anvilhttp.EndpointInfo, error) {
	if err := ValidateIdempotentEndpoint(e); err != nil {
		return anvilhttp.EndpointInfo{}, err
	}
	return anvilhttp.InspectIdempotent(e.transport)
}

// IdempotentHeaders returns an endpoint with application headers captured for exact
// replay.
func IdempotentHeaders[P, Q, B, M, R any](e IdempotentEndpoint[P, Q, B, M, R], fn func(context.Context, R) ([]anvilhttp.ResponseHeader, error)) IdempotentEndpoint[P, Q, B, M, R] {
	e.transport = anvilhttp.IdempotentHeaders(e.transport, fn)
	return e
}

// Handle resolves and authorizes the model before choosing the scope and transaction
// handler for execution or replay.
func (e IdempotentEndpoint[P, Q, B, M, R]) Handle(scope func(context.Context, Input[P, Q, B, M]) (idempotency.Scope, error), handler func(context.Context, *database.Tx, Input[P, Q, B, M]) (R, error)) anvilhttp.RouteRegistration {
	if err := ValidateIdempotentEndpoint(e); err != nil {
		return anvilhttp.InvalidRouteRegistration(err)
	}
	if scope == nil || handler == nil {
		return anvilhttp.InvalidRouteRegistration(safeerror.NewFault(fault.Invalid, "model-bound idempotency needs scope and transaction callbacks"))
	}
	return anvilhttp.PrepareIdempotent(e.transport, func(ctx context.Context, in anvilhttp.Input[P, Q, B]) (idempotency.Scope, anvilhttp.TransactionHandler[P, Q, B, R], error) {
		bound, err := resolveInput(ctx, e.resolver, in)
		if err != nil {
			return idempotency.Scope{}, nil, err
		}
		if e.authorization != nil {
			if err := authorizeResource(ctx, func() error { return (*e.authorization)(ctx, bound) }); err != nil {
				return idempotency.Scope{}, nil, err
			}
		}
		identity, err := scope(ctx, bound)
		return identity, func(ctx context.Context, tx *database.Tx, _ anvilhttp.Input[P, Q, B]) (R, error) {
			return handler(ctx, tx, bound)
		}, err
	})
}

// AuthenticatedIdempotentEndpoint combines a typed model resolver and resource
// authorization with actor-aware idempotency.
type AuthenticatedIdempotentEndpoint[P, Q, B, S, M, R any] struct {
	resolver      Resolver[P, M]
	authorization *func(context.Context, S, Input[P, Q, B, M]) error
	transport     anvilhttp.AuthenticatedIdempotentEndpoint[P, Q, B, S, R]
}

// BindAuthenticatedIdempotent attaches a typed model resolver to an authenticated
// idempotent endpoint.
func BindAuthenticatedIdempotent[P, Q, B, S, M, R any](endpoint anvilhttp.AuthenticatedIdempotentEndpoint[P, Q, B, S, R], resolver Resolver[P, M]) AuthenticatedIdempotentEndpoint[P, Q, B, S, M, R] {
	return AuthenticatedIdempotentEndpoint[P, Q, B, S, M, R]{transport: endpoint, resolver: resolver}
}

// AuthorizeAuthenticatedIdempotentResource returns an endpoint with actor-aware
// resource authorization before idempotent execution or replay.
func AuthorizeAuthenticatedIdempotentResource[P, Q, B, S, M, R any](endpoint AuthenticatedIdempotentEndpoint[P, Q, B, S, M, R], authorize func(context.Context, S, Input[P, Q, B, M]) error) AuthenticatedIdempotentEndpoint[P, Q, B, S, M, R] {
	endpoint.authorization = &authorize
	return endpoint
}

// ValidateAuthenticatedIdempotentEndpoint checks resource authorization, authenticated
// idempotency and model resolver declarations.
func ValidateAuthenticatedIdempotentEndpoint[P, Q, B, S, M, R any](e AuthenticatedIdempotentEndpoint[P, Q, B, S, M, R]) error {
	if e.authorization != nil && *e.authorization == nil {
		return safeerror.NewFault(fault.Invalid, "resource authorization callback is missing")
	}
	if err := validateEndpointDeclaration(func() error { return anvilhttp.ValidateAuthenticatedIdempotent(e.transport) }); err != nil {
		return err
	}
	return ValidateResolver(e.resolver)
}

// DescribeAuthenticatedIdempotentEndpoint validates the model-binding declaration and
// returns authentication and idempotency metadata.
func DescribeAuthenticatedIdempotentEndpoint[P, Q, B, S, M, R any](e AuthenticatedIdempotentEndpoint[P, Q, B, S, M, R]) (anvilhttp.EndpointInfo, error) {
	if err := ValidateAuthenticatedIdempotentEndpoint(e); err != nil {
		return anvilhttp.EndpointInfo{}, err
	}
	return anvilhttp.InspectAuthenticatedIdempotent(e.transport)
}

// AuthenticatedIdempotentHeaders returns an endpoint with application headers captured
// for exact replay.
func AuthenticatedIdempotentHeaders[P, Q, B, S, M, R any](e AuthenticatedIdempotentEndpoint[P, Q, B, S, M, R], fn func(context.Context, R) ([]anvilhttp.ResponseHeader, error)) AuthenticatedIdempotentEndpoint[P, Q, B, S, M, R] {
	e.transport = anvilhttp.AuthenticatedIdempotentHeaders(e.transport, fn)
	return e
}

// Handle resolves and authorizes the model before choosing the actor-aware scope and
// transaction handler for execution or replay.
func (e AuthenticatedIdempotentEndpoint[P, Q, B, S, M, R]) Handle(scope func(context.Context, S, Input[P, Q, B, M]) (idempotency.Scope, error), handler func(context.Context, *database.Tx, S, Input[P, Q, B, M]) (R, error)) anvilhttp.RouteRegistration {
	if err := ValidateAuthenticatedIdempotentEndpoint(e); err != nil {
		return anvilhttp.InvalidRouteRegistration(err)
	}
	if scope == nil || handler == nil {
		return anvilhttp.InvalidRouteRegistration(safeerror.NewFault(fault.Invalid, "authenticated model idempotency needs scope and transaction callbacks"))
	}
	return anvilhttp.PrepareAuthenticatedIdempotent(e.transport, func(ctx context.Context, actor S, in anvilhttp.Input[P, Q, B]) (idempotency.Scope, anvilhttp.TransactionHandler[P, Q, B, R], error) {
		bound, err := resolveInput(ctx, e.resolver, in)
		if err != nil {
			return idempotency.Scope{}, nil, err
		}
		if e.authorization != nil {
			if err := authorizeResource(ctx, func() error { return (*e.authorization)(ctx, actor, bound) }); err != nil {
				return idempotency.Scope{}, nil, err
			}
		}
		identity, err := scope(ctx, actor, bound)
		return identity, func(ctx context.Context, tx *database.Tx, _ anvilhttp.Input[P, Q, B]) (R, error) {
			return handler(ctx, tx, actor, bound)
		}, err
	})
}
