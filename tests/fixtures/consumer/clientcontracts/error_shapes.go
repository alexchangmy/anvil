package clientcontracts

import (
	"context"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/idempotency"
)

// doc-example:begin strict-error-dtos

//anvil:dto http=error
type ServiceFailure struct {
	Code anvilhttp.ErrorCode `json:"code"`
}

//anvil:dto http=error
type QueueFailure struct {
	Reason anvilhttp.ErrorCode `json:"reason"`
}

// doc-example:end strict-error-dtos

//anvil:dto http=response
type QueueStatus struct {
	Ready bool `json:"ready"`
}

// doc-example:begin strict-queue-policy
var queueBusy = anvilhttp.DefineError("queue_busy", 409, "Queue is busy.")
var invalidInput = anvilhttp.DefineError("invalid_request", 400, "Invalid request.")

func queueScope(parent anvilhttp.Scope) anvilhttp.Scope {
	id := anvilhttp.IdempotencySource
	return anvilhttp.DefineScope("/queues", "queues").Within(parent).WithErrorPolicy(
		anvilhttp.DefineErrorPolicy(QueueFailureErrorShape(),
			anvilhttp.MapFailures(invalidInput, anvilhttp.BadRequest, anvilhttp.Conflict,
				anvilhttp.Forbidden, anvilhttp.MethodNotAllowed, anvilhttp.MFARequired,
				anvilhttp.NotAcceptable, anvilhttp.NotFound, anvilhttp.PayloadTooLarge,
				anvilhttp.PreconditionFailed, anvilhttp.RangeNotSatisfiable, anvilhttp.RequestTimeout,
				anvilhttp.Unauthenticated, anvilhttp.UnsupportedMediaType, anvilhttp.ValidationFailed,
				id(idempotency.BadKey), id(idempotency.Mismatch)),
			anvilhttp.MapFailures(anvilhttp.RateLimited, anvilhttp.RateLimited, id(idempotency.Capacity)),
			anvilhttp.MapFailures(anvilhttp.Unavailable, anvilhttp.InternalError, anvilhttp.Unavailable, id(idempotency.Unavailable)),
			anvilhttp.MapFailures(id(idempotency.InProgress), id(idempotency.InProgress)),
		))
}

func queueRegistration(parent anvilhttp.Scope) anvilhttp.RouteRegistration {
	route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "probe", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/probe"))
	endpoint := anvilhttp.DefineEndpoint(route, anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), QueueStatusResponse(200),
		anvilhttp.Within(queueScope(parent)), anvilhttp.Errors(queueBusy))
	return endpoint.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (QueueStatus, error) {
		return QueueStatus{}, queueBusy
	})
}

// doc-example:end strict-queue-policy
