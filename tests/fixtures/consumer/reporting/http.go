package reporting

import (
	"context"

	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/datatable"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/pagination"
	"github.com/alexchangmy/anvil/value"
)

// doc-example:begin register-tables
func New(dependencies datatable.Dependencies, config datatable.Config) (*datatable.Manager, error) {
	return datatable.New(dependencies, config, Members.Registration(), NumericLevels.Registration(), Orders.Registration(), Totals.Registration())
}

// doc-example:end register-tables

func ListMembers(ctx context.Context, manager *datatable.Manager, guard auth.Guard[Operator], request datatable.Request) (orm.PageResult[MemberRow], error) {
	return Members.Query(ctx, manager, FromGuard(guard), request)
}

// DownloadRoute composes the existing authenticated endpoint and seekable file
// response. The framework owns response ranges and artifact cleanup. The route
// declares the manager's download deadline, which covers generation and transfer.
func DownloadRoute(manager *datatable.Manager, binding anvilhttp.GuardBinding[Operator], presentation datatable.Presentation) anvilhttp.RouteRegistration {
	reportsMembersCsvRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "reports.members.csv", Method: anvilhttp.GET, Access: anvilhttp.Guarded}, anvilhttp.StaticPath("/reports/members.csv"))
	endpoint := datatable.DownloadEndpoint(Members,
		reportsMembersCsvRoute,
		anvilhttp.EmptyQuery(), anvilhttp.DownloadResponse("text/csv; charset=utf-8"),
	)
	endpoint = anvilhttp.ConfigureEndpoint(endpoint, anvilhttp.Timeout(manager.DownloadTimeout()))

	return anvilhttp.Authenticated(endpoint, binding, binding.AnyActor()).Handle(func(ctx context.Context, _ Operator, _ anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (anvilhttp.Download, error) {
		return Members.Download(ctx, manager, FromGuard(binding.Guard()), datatable.Request{}, datatable.ExportOptions{Format: datatable.CSV, Presentation: presentation})
	})
}

// ReportsRead is the scope a credential carries to query the members report.
var ReportsRead = auth.DefineAccessScope[Operator]("reports.read")

// QueryRoute returns table errors unchanged; the framework owns client rejection
// classification and current guard/policy checks.
func QueryRoute(manager *datatable.Manager, binding anvilhttp.GuardBinding[Operator]) anvilhttp.RouteRegistration {
	scopes, err := auth.NewAccessScopes(ReportsRead)
	if err != nil {
		return anvilhttp.InvalidRouteRegistration(err)
	}
	reportsMembersQueryRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "reports.members.query", Method: anvilhttp.POST, Access: anvilhttp.Guarded}, anvilhttp.StaticPath("/reports/members/query"))
	endpoint := datatable.QueryEndpoint(Members,
		reportsMembersQueryRoute,
		anvilhttp.EmptyQuery(),
	)

	return anvilhttp.Authenticated(endpoint, binding, anvilhttp.AllOf(anvilhttp.Scopes(scopes))).Handle(func(ctx context.Context, _ Operator, in anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, datatable.Request]) (pagination.NumberedResponse[MemberRow], error) {
		page, err := ListMembers(ctx, manager, binding.Guard(), in.Body)
		if err != nil {
			return pagination.NumberedResponse[MemberRow]{}, err
		}
		rows := page.Items
		if rows == nil {
			rows = []MemberRow{}
		}
		return pagination.NumberedResponse[MemberRow]{
			Data:  rows,
			Meta:  pagination.NumberedMeta{Number: page.Number, Size: page.Size, Total: page.Total, Pages: page.Pages},
			Links: pagination.Links{Next: value.Null[string](), Previous: value.Null[string]()},
		}, nil
	})
}
