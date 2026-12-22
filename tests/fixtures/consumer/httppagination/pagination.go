// Package httppagination proves thin pagination with an independent consumer.
package httppagination

import (
	"context"

	"anvil.test/consumer/mutatorqueries"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/pagination"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

// doc-example:begin pagination-filters-and-response

// MemberFilters are the optional filters of the member list.
//
//anvil:query
type MemberFilters struct {
	Email value.Optional[string] `query:"email"`
}

// MemberResponse is one member in the list.
//
//anvil:dto http=response
type MemberResponse struct {
	ID       model.ID[mutatorqueries.Member]                `json:"id"`
	Email    mutatorqueries.DisplayEmail                    `json:"email"`
	Nickname value.Nullable[mutatorqueries.DisplayNickname] `json:"nickname"`
}

// doc-example:end pagination-filters-and-response

// Member is the application's model; mutatorqueries.Members is its generated table.
type Member = mutatorqueries.Member

// doc-example:begin paginated-list-endpoint
type ListRequest = pagination.Request[anvilhttp.NoPath, MemberFilters]

var List = func() pagination.NumberedEndpoint[anvilhttp.NoPath, MemberFilters, MemberResponse] {
	membersIndexRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "members.index", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/members"))
	return pagination.DefineNumbered(
		membersIndexRoute,
		MemberFiltersDescriptor(), MemberResponseJSON(), pagination.DefaultConfig(),
	)
}()

// doc-example:end paginated-list-endpoint

type Service interface {
	List(context.Context, ListRequest) (orm.PageResult[MemberResponse], error)
}

func Router(service Service) (*anvilhttp.Router, error) {
	return anvilhttp.NewRouter(pagination.Handle(List, service.List))
}

// doc-example:begin paginated-list-service
// DatabaseService reads pages through the generated member table and the framework's
// parsed page request. The endpoint owns page metadata, JSON contracts and links.
type DatabaseService struct{ DB database.Executor }

func (s DatabaseService) List(ctx context.Context, in ListRequest) (orm.PageResult[MemberResponse], error) {
	builder := memberQuery(in.Filters)
	page, err := orm.Paginate(ctx, s.DB, builder, in.Page)
	if err != nil {
		return orm.PageResult[MemberResponse]{}, err
	}
	return pagination.MapPage(ctx, page, PresentMember)
}

// doc-example:end paginated-list-service

// doc-example:begin member-presenter
// PresentMember explicitly chooses read accessors. Persisted identity stays
// model-owned and untouched; a getter failure aborts the complete response.
func PresentMember(member mutatorqueries.Member) (MemberResponse, error) {
	email, err := member.AccessEmail()
	if err != nil {
		return MemberResponse{}, err
	}
	nickname, err := member.AccessNickname()
	if err != nil {
		return MemberResponse{}, err
	}
	return MemberResponse{ID: member.ID, Email: email, Nickname: nickname}, nil
}

// doc-example:end member-presenter

// doc-example:begin member-query
func memberQuery(filters MemberFilters) orm.Query[mutatorqueries.Member] {
	builder := mutatorqueries.Members.Query()
	if email, set := filters.Email.Get(); set {
		builder = builder.Where(orm.Eq(mutatorqueries.Members.Email, email))
	}
	return builder
}

// doc-example:end member-query
