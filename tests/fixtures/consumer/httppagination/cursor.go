package httppagination

import (
	"context"

	"github.com/alexchangmy/anvil/database/orm"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/pagination"
)

// doc-example:begin http-cursor-pagination-cursor-list-request
type CursorListRequest = pagination.CursorRequest[anvilhttp.NoPath, MemberFilters, Member]
type CursorListResult = pagination.CursorResult[Member, MemberResponse]

var CursorList = func() pagination.CursorEndpoint[anvilhttp.NoPath, MemberFilters, Member, MemberResponse] {
	membersCursorRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "members.cursor", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/members/cursor"))
	return pagination.DefineCursor[Member](
		membersCursorRoute,
		MemberFiltersDescriptor(), MemberResponseJSON(), pagination.DefaultCursorConfig(),
	)
}()

// doc-example:end http-cursor-pagination-cursor-list-request

type CursorService interface {
	CursorList(context.Context, CursorListRequest) (CursorListResult, error)
}

func CursorRouter(service CursorService) (*anvilhttp.Router, error) {
	return anvilhttp.NewRouter(pagination.Handle(CursorList, service.CursorList))
}

// doc-example:begin http-cursor-pagination-example-2
func (s DatabaseService) CursorList(ctx context.Context, in CursorListRequest) (CursorListResult, error) {
	page, err := orm.CursorPaginate(ctx, s.DB, memberQuery(in.Filters), in.Page)
	if err != nil {
		return CursorListResult{}, err
	}
	return pagination.MapCursorPage(ctx, page, PresentMember)
}

// doc-example:end http-cursor-pagination-example-2
