package compilefail

import (
	"context"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/datatable"
	h "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/pagination"
)

type row struct{ Name string }
type other struct{ ID int }
type actor struct{ ID int }
type authority struct{ Tenant int }
type request struct{ Request datatable.Request }
type wrongRequest struct{ Request datatable.Request }

var table datatable.Table[struct{}, row, authority]
var query = datatable.QueryEndpoint(table, h.DefineRoute(h.RouteSpec{ID: "query", Method: h.POST, Access: h.Guarded}, h.StaticPath("/query")), h.EmptyQuery())
var binding h.GuardBinding[actor]
var scopes, _ = auth.NewAccessScopes(auth.DefineAccessScope[actor]("table.read"))
var _ = h.Authenticated(query, binding, h.AllOf(h.Scopes(scopes))).Handle(func(context.Context, authority, h.Input[h.NoPath, h.NoQuery, datatable.Request]) (pagination.NumberedResponse[row], error) {
	return pagination.NumberedResponse[row]{}, nil
})
