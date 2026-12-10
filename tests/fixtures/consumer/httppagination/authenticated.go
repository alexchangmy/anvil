package httppagination

import (
	"context"

	"anvil.test/consumer/internal/authfixture"
	"anvil.test/consumer/mutatorqueries"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/database/orm"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/pagination"
)

type Actor = authfixture.Actor

func guardedRoute(id anvilhttp.RouteID, path string) anvilhttp.Route[anvilhttp.NoPath] {
	return anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: id, Method: anvilhttp.GET, Access: anvilhttp.Guarded}, anvilhttp.StaticPath(path))
}

var GuardedList = func() pagination.NumberedEndpoint[anvilhttp.NoPath, MemberFilters, MemberResponse] {
	membersSecureRoute := guardedRoute("members.secure", "/members/secure")
	return pagination.DefineNumbered(membersSecureRoute, MemberFiltersDescriptor(), MemberResponseJSON(), pagination.DefaultConfig())
}()
var GuardedSimpleList = func() pagination.SimpleEndpoint[anvilhttp.NoPath, MemberFilters, MemberResponse] {
	membersSecureSimpleRoute := guardedRoute("members.secure_simple", "/members/secure-simple")
	return pagination.DefineSimple(membersSecureSimpleRoute, MemberFiltersDescriptor(), MemberResponseJSON(), pagination.DefaultConfig())
}()
var GuardedCursorList = func() pagination.CursorEndpoint[anvilhttp.NoPath, MemberFilters, mutatorqueries.Member, MemberResponse] {
	membersSecureCursorRoute := guardedRoute("members.secure_cursor", "/members/secure-cursor")
	return pagination.DefineCursor[mutatorqueries.Member](membersSecureCursorRoute, MemberFiltersDescriptor(), MemberResponseJSON(), pagination.DefaultCursorConfig())
}()

// doc-example:begin http-pagination-authenticated-numbered
func AuthenticatedNumbered(guarded pagination.NumberedEndpoint[anvilhttp.NoPath, MemberFilters, MemberResponse], binding anvilhttp.GuardBinding[Actor], read auth.AccessScopes[Actor]) pagination.AuthenticatedNumberedEndpoint[anvilhttp.NoPath, MemberFilters, Actor, MemberResponse] {
	return pagination.Authenticated(guarded, binding, anvilhttp.AllOf(anvilhttp.Scopes(read)))
}

// doc-example:end http-pagination-authenticated-numbered
func AuthenticatedSimple(binding anvilhttp.GuardBinding[Actor], read auth.AccessScopes[Actor]) pagination.AuthenticatedSimpleEndpoint[anvilhttp.NoPath, MemberFilters, Actor, MemberResponse] {
	return pagination.Authenticated(GuardedSimpleList, binding, anvilhttp.AllOf(anvilhttp.Scopes(read)))
}
func AuthenticatedCursor(binding anvilhttp.GuardBinding[Actor], read auth.AccessScopes[Actor]) pagination.AuthenticatedCursorEndpoint[anvilhttp.NoPath, MemberFilters, mutatorqueries.Member, Actor, MemberResponse] {
	return pagination.Authenticated(GuardedCursorList, binding, anvilhttp.AllOf(anvilhttp.Scopes(read)))
}

type AuthenticatedService interface {
	List(context.Context, Actor, ListRequest) (orm.PageResult[MemberResponse], error)
	SimpleList(context.Context, Actor, ListRequest) (orm.SimplePage[MemberResponse], error)
	CursorList(context.Context, Actor, CursorListRequest) (CursorListResult, error)
}

func AuthenticatedRouter(binding anvilhttp.GuardBinding[Actor], read auth.AccessScopes[Actor], service AuthenticatedService) (*anvilhttp.Router, error) {
	endpoint := AuthenticatedNumbered(GuardedList, binding, read)

	membersSecureSimpleEndpoint := AuthenticatedSimple(binding, read)
	membersSecureCursorEndpoint := AuthenticatedCursor(binding, read)

	return anvilhttp.NewRouter(pagination.HandleAuthenticated(endpoint, service.List), pagination.HandleAuthenticated(membersSecureSimpleEndpoint, service.SimpleList), pagination.HandleAuthenticated(membersSecureCursorEndpoint, service.CursorList))
}
