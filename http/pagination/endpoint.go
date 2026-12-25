package pagination

import (
	"context"
	"errors"

	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/fault"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/internal/routecontract"
	"github.com/alexchangmy/anvil/internal/safeerror"
	"github.com/alexchangmy/anvil/validation"
)

// NumberedEndpoint receives typed page input and expects an ORM page of explicit
// response DTOs. Handle supplies metadata and navigation before JSON encoding.
type NumberedEndpoint[P, F, T any] = pageEndpoint[P, F, orm.PageRequest, orm.PageResult[T], NumberedResponse[T]]

// SimpleEndpoint is the corresponding count-free transport contract.
type SimpleEndpoint[P, F, T any] = pageEndpoint[P, F, orm.PageRequest, orm.SimplePage[T], SimpleResponse[T]]

type pageCore struct {
	links LinkMode
	err   error
}

type pageEndpoint[P, F, W, Page, Response any] struct {
	pageCore
	transport      anvilhttp.Endpoint[P, parameters[F, W], anvilhttp.NoBody, Response]
	validateWindow func(W) error
	classify       func(error) error
	finish         func(pageRequest[P, F, W], Page, func(W) (string, error)) (Response, error)
}

// DefineNumbered composes generated filters, defaulted pagination and a declared
// item DTO. The endpoint accepts no request body; ordinary route/method rules
// apply. Config.Links=PublicLinks requires PublicURLs; ApplyMiddleware rejects a
// router whose PublicLinks routes are not covered by it.
func DefineNumbered[P, F, T any](route anvilhttp.Route[P], filters anvilhttp.Query[F], item contract.JSON[T], config Config, options ...anvilhttp.EndpointOption) NumberedEndpoint[P, F, T] {
	return Configure(newOffsetEndpoint(route, filters, NumberedJSON(item), config, numberedResponse[P, F, T](config.navigation())), options...)
}

// DefineSimple creates the same thin handler boundary without a count query or
// fabricated total metadata. Handlers return orm.SimplePage[T].
func DefineSimple[P, F, T any](route anvilhttp.Route[P], filters anvilhttp.Query[F], item contract.JSON[T], config Config, options ...anvilhttp.EndpointOption) SimpleEndpoint[P, F, T] {
	return Configure(newOffsetEndpoint(route, filters, SimpleJSON(item), config, simpleResponse[P, F, T](config.navigation())), options...)
}
func newOffsetEndpoint[P, F, Page, Response any](route anvilhttp.Route[P], filters anvilhttp.Query[F], response contract.JSON[Response], config Config, finish func(Request[P, F], Page, func(orm.PageRequest) (string, error)) (Response, error)) pageEndpoint[P, F, orm.PageRequest, Page, Response] {
	maximumPage := config.maximumPage()
	validate := func(page orm.PageRequest) error {
		if err := page.Validate(); err != nil {
			return err
		}
		if page.Size > config.MaximumSize {
			return safeerror.NewFault(fault.Invalid, "page size exceeds endpoint maximum")
		}
		if page.Number > maximumPage {
			return errBeyondMaximumPage
		}
		return nil
	}
	return newPageEndpoint(route, pageQuery(filters, config), pageRules[F](config), response, config.Links, config.Validate(), validate, finish)
}

// errBeyondMaximumPage lets navigation omit a link the endpoint would reject.
var errBeyondMaximumPage = safeerror.NewFault(fault.Invalid, "page exceeds endpoint maximum depth")

// newPageEndpoint retains the error of the configuration beside the route, so that a
// scope among the options is part of the name that Validate reports.
func newPageEndpoint[P, F, W, Page, Response any](route anvilhttp.Route[P], parameters anvilhttp.Query[parameters[F, W]], rules validation.Rule[parameters[F, W]], response contract.JSON[Response], links LinkMode, err error, validate func(W) error, finish func(pageRequest[P, F, W], Page, func(W) (string, error)) (Response, error)) pageEndpoint[P, F, W, Page, Response] {
	return pageEndpoint[P, F, W, Page, Response]{
		transport: anvilhttp.ValidateQuery(anvilhttp.DefineEndpoint(route, parameters, anvilhttp.EmptyBody(), anvilhttp.JSONResponse(200, response)), rules),
		pageCore:  pageCore{links: links, err: err}, validateWindow: validate, finish: finish,
	}
}

// Validate checks retained errors, pagination callbacks, link mode and the underlying
// endpoint.
func Validate[P, F, W, Page, Response any](e pageEndpoint[P, F, W, Page, Response]) error {
	if e.err != nil {
		return routecontract.Refused(string(EndpointMethod(e)), EndpointPattern(e), string(EndpointID(e)), e.err)
	}
	if e.finish == nil || e.validateWindow == nil || e.links != RelativeLinks && e.links != PublicLinks {
		return safeerror.NewFault(fault.Invalid, "pagination endpoint is not defined")
	}
	return anvilhttp.ValidateEndpoint(e.transport)
}

// EndpointID returns the pagination endpoint's route identifier.
func EndpointID[P, F, W, Page, Response any](e pageEndpoint[P, F, W, Page, Response]) anvilhttp.RouteID {
	return anvilhttp.EndpointID(e.transport)
}

// EndpointMethod returns the pagination endpoint's HTTP method.
func EndpointMethod[P, F, W, Page, Response any](e pageEndpoint[P, F, W, Page, Response]) anvilhttp.Method {
	return anvilhttp.EndpointMethod(e.transport)
}

// EndpointPattern returns the pagination endpoint's path template.
func EndpointPattern[P, F, W, Page, Response any](e pageEndpoint[P, F, W, Page, Response]) string {
	return anvilhttp.EndpointPattern(e.transport)
}

// Inspect validates the pagination declaration and returns endpoint metadata.
func Inspect[P, F, W, Page, Response any](e pageEndpoint[P, F, W, Page, Response]) (anvilhttp.EndpointInfo, error) {
	if err := Validate(e); err != nil {
		return anvilhttp.EndpointInfo{}, err
	}
	return anvilhttp.InspectEndpoint(e.transport)
}

// ValidatePath returns a pagination endpoint with the supplied path validation rules.
func ValidatePath[P, F, W, Page, Response any](e pageEndpoint[P, F, W, Page, Response], rules ...validation.Rule[P]) pageEndpoint[P, F, W, Page, Response] {
	e.transport = anvilhttp.ValidatePath(e.transport, rules...)
	return e
}

// ValidateFilters reuses generated field rules without adding a synthetic
// 'filters' prefix to actual query names or exported validation metadata.
func ValidateFilters[P, F, W, Page, Response any](e pageEndpoint[P, F, W, Page, Response], rules ...validation.Rule[F]) pageEndpoint[P, F, W, Page, Response] {
	e.transport = anvilhttp.ValidateQuery(e.transport, validation.Embed(validation.All(rules...), func(input parameters[F, W]) F { return input.Filters }))
	return e
}

// URL builds a page URL from concrete route, filter and ORM request values. It
// uses the same query codecs/default declarations as the handler boundary and
// never derives an origin from an arbitrary incoming request Host.
func URL[P, F, W, Page, Response any](e pageEndpoint[P, F, W, Page, Response], ctx context.Context, path P, filters F, page W) (string, error) {
	if err := Validate(e); err != nil {
		return "", err
	}
	if err := e.validateWindow(page); err != nil {
		return "", err
	}
	relative, err := e.transport.URL(ctx, path, parameters[F, W]{Filters: filters, Page: page})
	if err != nil {
		return "", err
	}
	if e.links == PublicLinks {
		return anvilhttp.PublicURL(ctx, relative)
	}
	return relative, nil
}

// Handle binds a domain page read. Input validation completes first; response
// metadata and links are completed before native JSON commits any success bytes.
func Handle[P, F, W, Page, Response any](e pageEndpoint[P, F, W, Page, Response], handler func(context.Context, pageRequest[P, F, W]) (Page, error)) anvilhttp.RouteRegistration {
	if err := Validate(e); err != nil {
		return anvilhttp.InvalidRouteRegistration(err)
	}
	if handler == nil {
		return e.transport.Handle(nil)
	}
	return pageEndpointWithLinkRequirements(e).transport.Handle(func(ctx context.Context, input anvilhttp.Input[P, parameters[F, W], anvilhttp.NoBody]) (Response, error) {
		request := request(input)
		page, err := handler(ctx, request)
		return pageEndpointComplete(e, ctx, request, page, err)
	})
}

// pageEndpointWithLinkRequirements declares, innermost on the route, that
// PublicLinks generate absolute URLs. ApplyMiddleware then rejects a router that
// lacks PublicURLs; without that check each request fails with a 500.
func pageEndpointWithLinkRequirements[P, F, W, Page, Response any](e pageEndpoint[P, F, W, Page, Response]) pageEndpoint[P, F, W, Page, Response] {
	if e.links == PublicLinks {
		e.transport = anvilhttp.ConfigureEndpoint(e.transport, anvilhttp.Use(anvilhttp.RequirePublicURLs()))
	}
	return e
}

// pageEndpointComplete is the shared post-handler boundary for public and authenticated pages.
func pageEndpointComplete[P, F, W, Page, Response any](e pageEndpoint[P, F, W, Page, Response], ctx context.Context, request pageRequest[P, F, W], page Page, err error) (Response, error) {
	if err != nil {
		if e.classify != nil {
			err = e.classify(err)
		}
		return *new(Response), err
	}
	// The handler's outcome is authoritative: an expired deadline does not
	// discard its page, while a cancelled request publishes none.
	if err := ctx.Err(); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return *new(Response), err
	}
	// Links are bounded work that must finish past that deadline. They still
	// read the request's values.
	links := context.WithoutCancel(ctx)
	response, err := e.finish(request, page, func(target W) (string, error) {
		return URL(e, links, request.Path, request.Filters, target)
	})
	if err != nil {
		return *new(Response), anvilhttp.InternalError.WithCause(err)
	}
	return response, nil
}
