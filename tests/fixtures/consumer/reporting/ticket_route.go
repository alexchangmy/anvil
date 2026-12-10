package reporting

import (
	"context"

	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/auth/token"
	"github.com/alexchangmy/anvil/datatable"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/secret"
)

// MemberTicketEndpoint declares a ticket-only download with a concrete operator.
func MemberTicketEndpoint(binding anvilhttp.GuardBinding[Operator], tokens *token.Tokens[Operator, model.ID[Operator]]) anvilhttp.TicketEndpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, Operator, anvilhttp.Download] {
	reportsTicketRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "reports.ticket", Method: anvilhttp.GET, Access: anvilhttp.Guarded}, anvilhttp.StaticPath("/reports/ticket"))
	endpoint := datatable.DownloadEndpoint(Members,
		reportsTicketRoute,
		anvilhttp.EmptyQuery(), anvilhttp.DownloadResponse("text/csv; charset=utf-8"),
	)
	return ticketAuthentication(endpoint, binding, tokens)
}

// MemberTicketURL is the explicit secret-to-URL delivery boundary.
func MemberTicketURL(ctx context.Context, binding anvilhttp.GuardBinding[Operator], tokens *token.Tokens[Operator, model.ID[Operator]], ticket secret.String) (string, error) {
	endpoint := MemberTicketEndpoint(binding, tokens)
	return ticketURL(ctx, endpoint, ticket)
}

// MemberTicketRoute keeps the guard available when the deferred download opens.
func MemberTicketRoute(manager *datatable.Manager, binding anvilhttp.GuardBinding[Operator], tokens *token.Tokens[Operator, model.ID[Operator]]) anvilhttp.RouteRegistration {
	return MemberTicketEndpoint(binding, tokens).Handle(func(ctx context.Context, actor Operator, _ anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (anvilhttp.Download, error) {
		if !actor.CanExport {
			return anvilhttp.Download{}, auth.Forbidden
		}
		return Members.Download(ctx, manager, FromGuard(binding.Guard()), datatable.Request{}, datatable.ExportOptions{Format: datatable.CSV})
	})
}

// doc-example:begin ticket-authentication
func ticketAuthentication(endpoint anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, anvilhttp.Download], binding anvilhttp.GuardBinding[Operator], tokens *token.Tokens[Operator, model.ID[Operator]]) anvilhttp.TicketEndpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, Operator, anvilhttp.Download] {
	return anvilhttp.TicketAuthenticated(endpoint, binding, tokens, binding.AnyActor())
}

// doc-example:end ticket-authentication

// doc-example:begin authentication-example-3
func ticketURL(ctx context.Context, endpoint anvilhttp.TicketEndpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, Operator, anvilhttp.Download], ticket secret.String) (string, error) {
	return endpoint.URL(ctx, anvilhttp.NoPath{}, anvilhttp.NoQuery{}, ticket)
}

// doc-example:end authentication-example-3
