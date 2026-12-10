package httpendpoints

import (
	"context"
	"strings"

	"github.com/alexchangmy/anvil/auth"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/idempotency"
	"github.com/alexchangmy/anvil/validation"
)

// doc-example:begin flat-routes-6
// SavePageRequest carries the title submitted by an editor.
//
//anvil:dto http=body
type SavePageRequest struct {
	Title string `json:"title"`
}

// PageResource is the public representation returned after saving.
//
//anvil:dto role=response http=response
type PageResource struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

// doc-example:end flat-routes-6

// doc-example:begin page-contracts
// Admin is the authenticated editor passed to page handlers.
type Admin struct{ ID int64 }
type pageRequest = anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, SavePageRequest]
type pageService interface {
	Create(context.Context, Admin, pageRequest) (PageResource, error)
	Show(context.Context, pageRequest) (PageResource, error)
}

// PageProtected is the safe public failure for edits to protected pages.
var PageProtected = anvilhttp.DefineError("page.protected", 409, "The page is protected.")

func preparePage(_ context.Context, in pageRequest) (anvilhttp.NoQuery, SavePageRequest, error) {
	in.Body.Title = strings.TrimSpace(in.Body.Title)
	return in.Query, in.Body, nil
}

// doc-example:end page-contracts

func registerPage(adminGuard anvilhttp.GuardBinding[Admin], manage auth.AccessScopes[Admin], service pageService) anvilhttp.RouteRegistration {
	// doc-example:begin page-stage-inputs
	spec := anvilhttp.RouteSpec{ID: "pages.create", Method: anvilhttp.POST, Access: anvilhttp.Guarded}
	path := anvilhttp.StaticPath("/pages")
	adminScope := anvilhttp.DefineScope("/admin", "admin")
	query, body, response := anvilhttp.EmptyQuery(), SavePageBody(), PageResponse(201)
	pageRules := validation.Rules(SavePageRequestValidationFields().Title, validation.NonBlank[string]())
	createPage := service.Create
	// doc-example:end page-stage-inputs

	// doc-example:begin flat-routes-1
	route := anvilhttp.DefineRoute(spec, path)
	route = anvilhttp.ConfigureRoute(route, anvilhttp.Within(adminScope))
	endpoint := anvilhttp.DefineEndpoint(route, query, body, response)
	endpoint = anvilhttp.ConfigureEndpoint(endpoint, anvilhttp.Errors(PageProtected))
	endpoint = anvilhttp.PrepareEndpoint(endpoint, preparePage)
	endpoint = anvilhttp.ValidateBody(endpoint, pageRules)
	admin := anvilhttp.Authenticated(endpoint, adminGuard, anvilhttp.AllOf(anvilhttp.Scopes(manage)))
	return admin.Handle(createPage)
	// doc-example:end flat-routes-1
}

func replayablePage(route anvilhttp.Route[anvilhttp.NoPath], access anvilhttp.GuardBinding[Admin], manage auth.AccessScopes[Admin], store *idempotency.Store, definition idempotency.Definition) anvilhttp.AuthenticatedIdempotentEndpoint[anvilhttp.NoPath, anvilhttp.NoQuery, SavePageRequest, Admin, PageResource] {
	query, body, response := anvilhttp.EmptyQuery(), SavePageBody(), PageResponse(201)

	// doc-example:begin flat-routes-3
	endpoint := anvilhttp.DefineEndpoint(route, query, body, response)
	secured := anvilhttp.Authenticated(endpoint, access, anvilhttp.AllOf(anvilhttp.Scopes(manage)))
	return anvilhttp.IdempotentAuthenticated(secured, store, definition)
	// doc-example:end flat-routes-3
}

func pageRoutes(ctx context.Context, publicRoute anvilhttp.Route[anvilhttp.NoPath], guardedRoute anvilhttp.Route[anvilhttp.NoPath], adminGuard anvilhttp.GuardBinding[Admin], manage auth.AccessScopes[Admin], service pageService) ([]anvilhttp.RouteRegistration, string, error) {
	route := publicRoute
	query, body, response := anvilhttp.EmptyQuery(), SavePageBody(), PageResponse(200)
	endpoint := anvilhttp.DefineEndpoint(guardedRoute, query, body, response)
	showPage, createPage := service.Show, service.Create
	pathValue, queryValue := anvilhttp.NoPath{}, anvilhttp.NoQuery{}

	// doc-example:begin flat-routes-4
	public := anvilhttp.DefineEndpoint(route, query, body, response).Handle(showPage)
	admin := anvilhttp.Authenticated(endpoint, adminGuard, anvilhttp.AllOf(anvilhttp.Scopes(manage))).Handle(createPage)
	url, err := anvilhttp.DefineEndpoint(route, query, body, response).URL(ctx, pathValue, queryValue)
	if err != nil {
		return nil, "", err
	}
	// doc-example:end flat-routes-4
	return []anvilhttp.RouteRegistration{public, admin}, url, nil
}

func pageEndpoint(create anvilhttp.Route[anvilhttp.NoPath]) anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, SavePageRequest, PageResource] {
	// doc-example:begin flat-routes-5
	response := PageResponse(200)
	return anvilhttp.DefineEndpoint(create, anvilhttp.EmptyQuery(), SavePageBody(), response)
	// doc-example:end flat-routes-5
}
