package clientcontracts

import (
	"context"

	"anvil.test/consumer/reporting"
	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/contract/manifest"
	"github.com/alexchangmy/anvil/datatable"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/pagination"
)

// TableExportRequest is the consumer-owned ticket protocol.
//
//anvil:dto http=body
type TableExportRequest struct {
	Format  datatable.ExportFormat `json:"format"`
	Request datatable.Request      `json:"request"`
}

// TableExportResource preserves the complete custom ticket result.
//
//anvil:dto http=response
type TableExportResource struct {
	URL       string `json:"url"`
	ExpiresAt int64  `json:"expires_at"`
}

// TableDownloadQuery retains the complete file retrieval request.
//
//anvil:query
type TableDownloadQuery struct {
	Ticket string                 `query:"ticket"`
	Format datatable.ExportFormat `query:"format"`
}

// TableFilePath requires the concrete export identifier.
//
//anvil:path pattern=/exports/{key}
type TableFilePath struct{ Key int64 }

// TableIdentity exercises the canonical identifier's schema ownership.
//
//anvil:dto
type TableIdentity struct {
	Table contract.TableID `json:"table"`
}

// doc-example:begin datatable-3
func tableQuery[S, R, A any](table datatable.Table[S, R, A], id anvilhttp.RouteID, path string) anvilhttp.RouteRegistration {
	idRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: id, Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath(path))
	endpoint := datatable.QueryEndpoint(table, idRoute, anvilhttp.EmptyQuery())

	return endpoint.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, datatable.Request]) (pagination.NumberedResponse[R], error) {
		return pagination.NumberedResponse[R]{Data: []R{}}, nil
	})
}

// doc-example:end datatable-3

// TableBindingsManifest exercises ticket, direct-file, query-only and download-only tables.
func TableBindingsManifest(ctx context.Context) (*manifest.Manifest, error) {
	members, totals, orders := reporting.Members, reporting.Totals, reporting.Orders
	// doc-example:begin datatable-4
	issueReportRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "issue.report", Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/issue"))
	issueReportEndpoint := anvilhttp.DefineEndpoint(issueReportRoute, anvilhttp.EmptyQuery(), TableExportBody(), TableExportResponse(201))
	ticket := datatable.BindTicketExport(members, issueReportEndpoint, TableExportRequestValidationFields().Request)

	filesOpenRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "files.open", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/file"))
	download := datatable.DownloadEndpoint(members, filesOpenRoute, TableDownloadQueryDescriptor(), anvilhttp.DownloadResponse("text/csv"))

	filesAggregateRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "files.aggregate", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/aggregate"))
	aggregate := datatable.DownloadEndpoint(totals, filesAggregateRoute, anvilhttp.EmptyQuery(), anvilhttp.DownloadResponse("text/csv"))

	reportsDirectRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "reports.direct", Method: anvilhttp.GET, Access: anvilhttp.Public}, TableFilePathDescriptor())
	reportsDirectEndpoint := anvilhttp.DefineEndpoint(reportsDirectRoute, TableDownloadQueryDescriptor(), anvilhttp.EmptyBody(), anvilhttp.DownloadResponse("text/csv"))
	direct := datatable.BindFileExport(orders, reportsDirectEndpoint)
	// doc-example:end datatable-4
	router, err := anvilhttp.NewRouter(tableQuery(reporting.Members, "admin.inventory", "/members"), tableQuery(reporting.NumericLevels, "admin.levels", "/levels"),
		ticket.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, TableExportRequest]) (TableExportResource, error) {
			return TableExportResource{}, nil
		}),
		download.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, TableDownloadQuery, anvilhttp.NoBody]) (anvilhttp.Download, error) {
			return anvilhttp.Download{}, nil
		}),
		aggregate.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (anvilhttp.Download, error) {
			return anvilhttp.Download{}, nil
		}),
		direct.Handle(func(context.Context, anvilhttp.Input[TableFilePath, TableDownloadQuery, anvilhttp.NoBody]) (anvilhttp.Download, error) {
			return anvilhttp.Download{}, nil
		}),
	)
	if err != nil {
		return nil, err
	}
	registry, err := datatable.NewRegistry(reporting.Members.Registration(), reporting.NumericLevels.Registration(), reporting.Orders.Registration(), reporting.Totals.Registration())
	if err != nil {
		return nil, err
	}
	identity, err := TableIdentityJSON().Description()
	if err != nil {
		return nil, err
	}
	catalog, err := reporting.EnglishCatalog(ctx)
	if err != nil {
		return nil, err
	}
	return manifest.Build(ctx, manifest.Sources{HTTP: router, Tables: registry, Catalog: catalog, Schemas: []contract.Schema{identity}})
}
