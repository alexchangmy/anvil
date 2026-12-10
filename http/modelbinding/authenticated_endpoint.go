package modelbinding

import (
	"context"

	"github.com/alexchangmy/anvil/fault"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/internal/safeerror"
)

// AuthenticatedEndpoint retains two independent model types: the transport's
// subject S and the bound resource M. For an optional transport S is Optional[A].
// A resource lookup is not authorization; apply a concrete resource policy too.
type AuthenticatedEndpoint[P, Q, B, S, M, R any] struct {
	transport     AuthenticatedTransport[P, Q, B, S, R]
	resolver      Resolver[P, M]
	authorization *func(context.Context, S, Input[P, Q, B, M]) error
}

// BindAuthenticated connects a typed model resolver to an authenticated binding
// transport.
func BindAuthenticated[P, Q, B, S, M, R any](transport AuthenticatedTransport[P, Q, B, S, R], resolver Resolver[P, M]) AuthenticatedEndpoint[P, Q, B, S, M, R] {
	return AuthenticatedEndpoint[P, Q, B, S, M, R]{transport: transport, resolver: resolver}
}

// ValidateAuthenticatedEndpoint checks the authenticated transport, resolver and any
// resource-authorization callback.
func ValidateAuthenticatedEndpoint[P, Q, B, S, M, R any](e AuthenticatedEndpoint[P, Q, B, S, M, R]) error {
	if e.authorization != nil && *e.authorization == nil {
		return safeerror.NewFault(fault.Invalid, "resource authorization callback is missing")
	}
	if err := validateTransport(e.transport); err != nil {
		return err
	}
	return ValidateResolver(e.resolver)
}

// DescribeAuthenticatedEndpoint validates the model-binding declaration and returns
// transport metadata.
func DescribeAuthenticatedEndpoint[P, Q, B, S, M, R any](e AuthenticatedEndpoint[P, Q, B, S, M, R]) (anvilhttp.EndpointInfo, error) {
	if err := ValidateAuthenticatedEndpoint(e); err != nil {
		return anvilhttp.EndpointInfo{}, err
	}
	return e.transport.Description()
}

// Handle resolves and authorizes the bound model before invoking the typed subject
// handler at the transport's binding stage.
func (e AuthenticatedEndpoint[P, Q, B, S, M, R]) Handle(handler func(context.Context, S, Input[P, Q, B, M]) (R, error)) anvilhttp.RouteRegistration {
	if err := ValidateAuthenticatedEndpoint(e); err != nil {
		return anvilhttp.InvalidRouteRegistration(err)
	}
	if handler == nil {
		return anvilhttp.InvalidRouteRegistration(safeerror.NewFault(fault.Invalid, "authenticated model binding requires a handler"))
	}
	resolve := func(ctx context.Context, subject S, in anvilhttp.Input[P, Q, B]) (Input[P, Q, B, M], error) {
		bound, err := resolveInput(ctx, e.resolver, in)
		if err != nil {
			return Input[P, Q, B, M]{}, err
		}
		if e.authorization != nil {
			if err := authorizeResource(ctx, func() error { return (*e.authorization)(ctx, subject, bound) }); err != nil {
				return Input[P, Q, B, M]{}, err
			}
		}
		return bound, nil
	}
	// Framework transports resolve at their binding stage, before validation;
	// see Bind.
	return e.transport.HandleBound(func(ctx context.Context, subject S, in anvilhttp.Input[P, Q, B]) (func(context.Context, S, anvilhttp.Input[P, Q, B]) (R, error), error) {
		bound, err := resolve(ctx, subject, in)
		if err != nil {
			return nil, err
		}
		return func(ctx context.Context, subject S, in anvilhttp.Input[P, Q, B]) (R, error) {
			return handler(ctx, subject, Input[P, Q, B, M]{Request: in, Model: bound.Model})
		}, nil
	})
}

// AuthenticatedTransport requires explicit binding-stage ownership.
type AuthenticatedTransport[P, Q, B, S, R any] interface {
	// Validate checks the authenticated transport declaration.
	Validate() error
	// Description returns the authenticated endpoint's contract metadata.
	Description() (anvilhttp.EndpointInfo, error)
	// HandleBound registers a binding stage receiving the concrete subject and typed
	// request.
	HandleBound(anvilhttp.AuthenticatedBinding[P, Q, B, S, R]) anvilhttp.RouteRegistration
}
