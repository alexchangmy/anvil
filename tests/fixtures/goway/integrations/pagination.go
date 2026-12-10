// Package integrations exercises framework adapters with generated ORM model tables.
package integrations

import (
	"context"

	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/pagination"
)

//anvil:dto
type Response struct {
	Email string `json:"email"`
}

type Actor struct{ ID int64 }
type Filters struct{ Search string }
type Request = pagination.Request[anvilhttp.NoPath, Filters]
type CursorRequest = pagination.CursorRequest[anvilhttp.NoPath, Filters, models.User]
type CursorResult = pagination.CursorResult[models.User, Response]

var query = anvilhttp.DefineQuery(anvilhttp.DefaultQueryParam("search", anvilhttp.StringQuery[string](), "", func(f *Filters) *string { return &f.Search }))
var item = ResponseJSON()
var route = anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "orm.users", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/orm-users"))
var List = pagination.DefineNumbered(route, query, item, pagination.DefaultConfig())
var Simple = pagination.DefineSimple(route, query, item, pagination.DefaultConfig())
var Cursor = pagination.DefineCursor[models.User](route, query, item, pagination.DefaultCursorConfig())

func Present(user models.User) (Response, error) { return Response{Email: user.Email}, nil }
func Read(ctx context.Context, db database.Executor, request Request) (orm.PageResult[Response], error) {
	page, err := orm.Paginate(ctx, db, models.Users.Query(), request.Page)
	if err != nil {
		return orm.PageResult[Response]{}, err
	}
	return pagination.MapPage(ctx, page, Present)
}
func ReadCursor(ctx context.Context, db database.Executor, request CursorRequest) (CursorResult, error) {
	page, err := orm.CursorPaginate(ctx, db, models.Users.Query(), request.Page)
	if err != nil {
		return CursorResult{}, err
	}
	return pagination.MapCursorPage(ctx, page, Present)
}
