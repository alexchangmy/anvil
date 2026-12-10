package datatable

import (
	"fmt"

	"github.com/alexchangmy/anvil/contract"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/pagination"
	"github.com/alexchangmy/anvil/internal/safeerror"
	"github.com/alexchangmy/anvil/validation"
)

// QueryEndpoint declares a table query with its request and canonical numbered
// page contracts. Authentication may use an actor distinct from table authority A.
//
// Example: datatable.QueryEndpoint(table, route, http.EmptyQuery())
func QueryEndpoint[S, R, A, P, Q any](table Table[S, R, A], route anvilhttp.Route[P], query anvilhttp.Query[Q], options ...anvilhttp.EndpointOption) anvilhttp.Endpoint[P, Q, Request, pagination.NumberedResponse[R]] {
	var row contract.JSON[R]
	if table.Validate() == nil {
		row = table.definition.row
	}
	endpoint := anvilhttp.DefineEndpoint(route, query, anvilhttp.JSONBody(RequestJSON()), anvilhttp.JSONResponse(200, pagination.NumberedJSON(row)), options...)
	return anvilhttp.ConfigureEndpoint(endpoint, tableOperation(table, "QueryEndpoint", contract.TableQuery, ""))
}

// BindTicketExport preserves the endpoint's concrete request and ticket response.
// request explicitly selects a required top-level JSON property containing Request.
//
// Example: datatable.BindTicketExport(table, endpoint, requests.ExportRequestValidationFields().Request)
func BindTicketExport[S, R, A, P, Q, B, T any](table Table[S, R, A], endpoint anvilhttp.Endpoint[P, Q, B, T], request validation.Field[B, Request]) anvilhttp.Endpoint[P, Q, B, T] {
	if err := validation.ValidateField(request); err != nil {
		return anvilhttp.ConfigureEndpoint(endpoint, anvilhttp.InvalidEndpointOption(safeerror.Prefix(fmt.Sprintf("datatable.BindTicketExport table %q: invalid request-field declaration", table.ID()), err)))
	}
	return anvilhttp.ConfigureEndpoint(endpoint, tableOperation(table, "BindTicketExport", contract.TableTicketExport, validation.FieldName(request)))
}

// DownloadEndpoint declares a bodyless table download with the supplied query
// and file response. The manifest requires GET and an exportable registered table.
//
// Example: datatable.DownloadEndpoint(table, route, query, http.DownloadResponse("text/csv"))
func DownloadEndpoint[S, R, A, P, Q any](table Table[S, R, A], route anvilhttp.Route[P], query anvilhttp.Query[Q], response anvilhttp.Response[anvilhttp.Download], options ...anvilhttp.EndpointOption) anvilhttp.Endpoint[P, Q, anvilhttp.NoBody, anvilhttp.Download] {
	endpoint := anvilhttp.DefineEndpoint(route, query, anvilhttp.EmptyBody(), response, options...)
	return anvilhttp.ConfigureEndpoint(endpoint, tableOperation(table, "DownloadEndpoint", contract.TableDownload, ""))
}

// BindFileExport associates a direct file export while preserving its complete
// typed request, response media types, status and endpoint options.
//
// Example: datatable.BindFileExport(table, endpoint)
func BindFileExport[S, R, A, P, Q, B any](table Table[S, R, A], endpoint anvilhttp.Endpoint[P, Q, B, anvilhttp.Download]) anvilhttp.Endpoint[P, Q, B, anvilhttp.Download] {
	return anvilhttp.ConfigureEndpoint(endpoint, tableOperation(table, "BindFileExport", contract.TableFileExport, ""))
}

func tableOperation[S, R, A any](table Table[S, R, A], constructor string, kind contract.TableOperationKind, field string) anvilhttp.EndpointOption {
	if err := table.Validate(); err != nil {
		return anvilhttp.InvalidEndpointOption(safeerror.Prefix(fmt.Sprintf("datatable.%s table %q: invalid table declaration", constructor, table.ID()), err))
	}
	return anvilhttp.TableOperation(contract.TableOperationBinding{Table: table.ID(), Kind: kind, RequestField: field})
}
