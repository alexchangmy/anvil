package compilefail

import (
	"context"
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
var query = datatable.QueryEndpoint(table, h.Route[h.NoPath]{}, h.EmptyQuery())
var _ = query.Handle(func(context.Context, h.Input[h.NoPath, h.NoQuery, datatable.Request]) (pagination.NumberedResponse[other], error) {
	return pagination.NumberedResponse[other]{}, nil
})
