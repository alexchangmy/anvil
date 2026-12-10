package clientcontracts

import (
	"context"
	"errors"
	stdhttp "net/http"
	"net/netip"
	"strings"
	"sync"

	"github.com/alexchangmy/anvil/application"
	"github.com/alexchangmy/anvil/contract"
	anvilhttp "github.com/alexchangmy/anvil/http"
	idem "github.com/alexchangmy/anvil/idempotency"
	"github.com/alexchangmy/anvil/keyspace"
	"github.com/alexchangmy/anvil/ratelimit"
	"github.com/alexchangmy/anvil/secret"
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

// doc-example:begin strict-service-policy
var notAuthorized = anvilhttp.DefineError("not_authorized", 403, "Not authorized.")
var approvalDenied = anvilhttp.DefineError("approval_denied", 403, "An external reviewer owns this approval.")
var alreadyApproved = anvilhttp.DefineError("already_approved", 409, "Reservation already approved.")
var purposeMismatch = anvilhttp.DefineError("purpose_mismatch", 409, "The work belongs to a different purpose.")
var unknownReservation = anvilhttp.DefineError("reservation_unknown", 409, "Unknown reservation.")
var reservationConflict = anvilhttp.DefineError("reservation_conflict", 409, "Reservation conflict.")
var approvalRequired = anvilhttp.DefineError("approval_required", 409, "Approval required.")
var temporarilyUnavailable = anvilhttp.DefineError("temporarily_unavailable", 429, "Temporarily unavailable.")
var requestTooLarge = anvilhttp.DefineError("too_large", 413, "Request too large.")
var unsupportedContent = anvilhttp.DefineError("content_type", 415, "Unsupported content type.")

func workServiceScope(parent anvilhttp.Scope) anvilhttp.Scope {
	id := anvilhttp.IdempotencySource
	return anvilhttp.DefineScope("/service", "service").Within(parent).WithNoStore().WithErrorPolicy(
		anvilhttp.DefineErrorPolicy(ServiceFailureErrorShape(),
			anvilhttp.MapFailures(invalidInput, anvilhttp.BadRequest, anvilhttp.ValidationFailed, id(idem.BadKey)),
			anvilhttp.MapFailures(requestTooLarge, anvilhttp.PayloadTooLarge),
			anvilhttp.MapFailures(unsupportedContent, anvilhttp.UnsupportedMediaType),
			anvilhttp.MapFailures(temporarilyUnavailable, anvilhttp.RateLimited, anvilhttp.InternalError, anvilhttp.Unavailable,
				id(idem.Capacity), id(idem.Unavailable)),
			anvilhttp.MapFailures(notAuthorized, anvilhttp.Unauthenticated, anvilhttp.Forbidden, anvilhttp.MFARequired),
			anvilhttp.MapFailures(invalidInput, anvilhttp.NotFound, anvilhttp.MethodNotAllowed, anvilhttp.NotAcceptable,
				anvilhttp.RequestTimeout, anvilhttp.PreconditionFailed, anvilhttp.RangeNotSatisfiable),
			anvilhttp.MapFailures(reservationConflict, anvilhttp.Conflict, id(idem.Mismatch), id(idem.InProgress)),
		))
}

// doc-example:end strict-service-policy

var invitationRequired = anvilhttp.DefineError("invitation_required", 401, "An invitation is required.")
var invitationInvalid = anvilhttp.DefineError("invitation_invalid", 401, "Invalid invitation.")
var purposeUnavailable = anvilhttp.DefineError("purpose_unavailable", 403, "Applications for this purpose are closed.")
var applicationExists = anvilhttp.DefineError("application_exists", 409, "An application already exists.")
var nameTooLong = anvilhttp.DefineError("name_too_long", 422, "Work name is too long.")
var nameInvalid = anvilhttp.DefineError("name_invalid", 422, "Work names must be single path segments.")

type workHeaders struct {
	Purpose    string
	Invitation value.Optional[string]
}

var workPurpose = anvilhttp.HeaderParam("X-Work-Purpose", anvilhttp.StringQuery[string](), func(p *workHeaders) *string { return &p.Purpose })
var workParameters = anvilhttp.DefineQuery(workPurpose)
var applicationParameters = anvilhttp.DefineQuery(workPurpose, anvilhttp.OptionalHeaderParam("X-Work-Invitation", anvilhttp.StringQuery[string](),
	func(p *workHeaders) *value.Optional[string] { return &p.Invitation }))

type workInput = anvilhttp.Input[anvilhttp.NoPath, workHeaders, string]

// doc-example:begin work-request-quota
type workReservations struct {
	mu sync.Mutex

	// A reservation is either awaiting approval (false) or approved (true).
	byPurpose map[string]map[string]bool
}

func (r *workReservations) reserve(_ context.Context, in workInput) (QueueStatus, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	open, ok := r.byPurpose[in.Query.Purpose]
	if !ok {
		return QueueStatus{}, notAuthorized
	}
	if _, exists := open[in.Body]; exists {
		return QueueStatus{}, reservationConflict
	}
	for purpose, reservations := range r.byPurpose {
		if purpose != in.Query.Purpose {
			if _, exists := reservations[in.Body]; exists {
				return QueueStatus{}, purposeMismatch
			}
		}
	}
	if len(open) >= 8 {
		return QueueStatus{}, temporarilyUnavailable
	}
	open[in.Body] = false
	return QueueStatus{Ready: true}, nil
}

// doc-example:end work-request-quota

func (r *workReservations) approve(_ context.Context, in workInput) (QueueStatus, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	open := r.byPurpose[in.Query.Purpose]
	approved, exists := open[in.Body]
	if !exists {
		return QueueStatus{}, unknownReservation
	}
	if in.Query.Purpose == "external-review" {
		return QueueStatus{}, approvalDenied
	}
	if approved {
		return QueueStatus{}, alreadyApproved
	}
	open[in.Body] = true
	return QueueStatus{Ready: true}, nil
}

func (r *workReservations) release(_ context.Context, in workInput) (QueueStatus, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	open := r.byPurpose[in.Query.Purpose]
	approved, ok := open[in.Body]
	if !ok {
		return QueueStatus{}, unknownReservation
	}
	if !approved {
		return QueueStatus{}, approvalRequired
	}
	delete(open, in.Body)
	return QueueStatus{Ready: true}, nil
}

func (r *workReservations) status(_ context.Context, in workInput) (QueueStatus, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	approved, exists := r.byPurpose[in.Query.Purpose][in.Body]
	if !exists {
		return QueueStatus{}, unknownReservation
	}
	return QueueStatus{Ready: approved}, nil
}

type workHandler = anvilhttp.Handler[anvilhttp.NoPath, workHeaders, string, QueueStatus]

// WorkInvitation verifies an invitation to apply for one purpose. The application owns
// verification and supplies the purpose bound to a valid invitation.
type WorkInvitation func(context.Context, secret.String) (value.Optional[string], error)

func (verify WorkInvitation) application(handle workHandler) workHandler {
	return func(ctx context.Context, in workInput) (QueueStatus, error) {
		invitation, ok := in.Query.Invitation.Get()
		if !ok || invitation == "" {
			return QueueStatus{}, invitationRequired
		}
		grant, err := verify(ctx, secret.New(invitation))
		if err != nil {
			return QueueStatus{}, err
		}
		purpose, ok := grant.Get()
		if !ok {
			return QueueStatus{}, invitationInvalid
		}
		if purpose != in.Query.Purpose || purpose == "external-review" {
			return QueueStatus{}, purposeUnavailable
		}
		if len(in.Body) > 128 {
			return QueueStatus{}, nameTooLong
		}
		if in.Body == "." || in.Body == ".." || strings.ContainsAny(in.Body, "/\\") {
			return QueueStatus{}, nameInvalid
		}
		result, err := handle(ctx, in)
		switch err {
		case temporarilyUnavailable:
			return QueueStatus{}, anvilhttp.RateLimited
		case notAuthorized, approvalDenied:
			return QueueStatus{}, purposeUnavailable
		case reservationConflict, purposeMismatch, alreadyApproved:
			return QueueStatus{}, applicationExists
		}
		return result, err
	}
}

var workApplicationNoStore = anvilhttp.DefineMiddleware("work.no-store", func(next stdhttp.Handler) (stdhttp.Handler, error) {
	return stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	}), nil
})

// doc-example:begin work-request-options
type workRoute struct {
	name    anvilhttp.RouteID
	query   anvilhttp.Query[workHeaders]
	path    string
	bodyMax int64
	ip      ratelimit.Declaration[netip.Addr]
}

func defineWorkRoute(name anvilhttp.RouteID, query anvilhttp.Query[workHeaders], path string, bodyMax int64) workRoute {
	return workRoute{name, query, path, bodyMax, ratelimit.Define(ratelimit.Name("work-"+string(name)), keyspace.TextKeys[netip.Addr](), ratelimit.PerMinute(32))}
}

func (r workRoute) register(scope anvilhttp.Scope, store *ratelimit.Store, limits anvilhttp.EndpointLimits,
	handle workHandler, direct ...anvilhttp.ErrorDeclarationOption) anvilhttp.RouteRegistration {
	limiter, err := r.ip.Bind(store)
	if err != nil {
		return anvilhttp.InvalidRouteRegistration(err)
	}
	route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: r.name, Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath(r.path))
	endpoint := anvilhttp.DefineEndpoint(route, r.query, anvilhttp.JSONBody(contract.StringJSON[string]()), QueueStatusResponse(200),
		anvilhttp.Within(scope), anvilhttp.Use(anvilhttp.RateLimitByIP(limiter)), anvilhttp.BodyLimit(r.bodyMax), anvilhttp.Limits(limits), anvilhttp.Errors(direct...))
	return anvilhttp.ValidateBody(endpoint, validation.NonBlank[string]()).Handle(handle)
}

// doc-example:end work-request-options

var reserveWork = defineWorkRoute("reserve", workParameters, "/reservations", 4<<10)
var approveWork = defineWorkRoute("approve", workParameters, "/approvals", 4<<10)
var inspectWork = defineWorkRoute("inspect", workParameters, "/reports", 64<<10)
var releaseWork = defineWorkRoute("release", workParameters, "/releases", 64<<10)
var startWork = defineWorkRoute("start", applicationParameters, "/start", 4<<10)
var submitWork = defineWorkRoute("submit", applicationParameters, "", 64<<10)
var statusWork = defineWorkRoute("status", applicationParameters, "/status", 4<<10)

// doc-example:begin configured-work-requests
// WorkApplication assembles public work reservations and their client contracts.
func WorkApplication(ctx context.Context, settings application.Settings, proxy anvilhttp.TrustedProxyConfig, store *ratelimit.Store, verify WorkInvitation) (*application.App, error) {
	if verify == nil {
		return nil, errors.New("work application requires an invitation verifier")
	}
	parent := anvilhttp.DefineScope("/api/work/v1", "work")
	service := workServiceScope(parent)
	applications := anvilhttp.DefineScope("/applications", "applications").Within(parent).WithMiddleware(workApplicationNoStore)
	reservations := &workReservations{byPurpose: map[string]map[string]bool{"build": {}, "review": {}, "external-review": {}}}
	ordinary := anvilhttp.DefaultEndpointLimits()
	strict := ordinary
	strict.Response.Bytes = min(strict.Response.Bytes, 16_384)
	strict.Response.Depth = min(strict.Response.Depth, 31)
	return application.New(settings).Use(anvilhttp.TrustedProxy(proxy)).HTTP(func(application.Services) ([]anvilhttp.RouteRegistration, error) {
		return []anvilhttp.RouteRegistration{
			reserveWork.register(service, store, strict, reservations.reserve, notAuthorized, reservationConflict, purposeMismatch, temporarilyUnavailable),
			approveWork.register(service, store, strict, reservations.approve, unknownReservation, approvalDenied, alreadyApproved),
			inspectWork.register(service, store, strict, reservations.status, unknownReservation),
			releaseWork.register(service, store, strict, reservations.release, unknownReservation, approvalRequired),
			startWork.register(applications, store, ordinary, verify.application(reservations.reserve), invitationRequired, invitationInvalid, purposeUnavailable, nameTooLong, nameInvalid, applicationExists),
			submitWork.register(applications, store, ordinary, verify.application(reservations.approve), invitationRequired, invitationInvalid, purposeUnavailable, nameTooLong, nameInvalid, applicationExists, unknownReservation),
			statusWork.register(applications, store, ordinary, verify.application(reservations.status), invitationRequired, invitationInvalid, purposeUnavailable, nameTooLong, nameInvalid, unknownReservation),
			queueRegistration(parent),
		}, nil
	}).Build(ctx)
}

// doc-example:end configured-work-requests
