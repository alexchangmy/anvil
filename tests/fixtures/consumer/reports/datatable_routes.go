package reports

import (
	"context"

	"anvil.test/consumer/reporting"
	"github.com/alexchangmy/anvil/auth/token"
	"github.com/alexchangmy/anvil/clock"
	"github.com/alexchangmy/anvil/datatable"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
)

type (
	Operator  = reporting.Operator
	Authority = reporting.Authority
)

var FromGuard = reporting.FromGuard

// doc-example:begin table-routes-config
func TableRoutesConfig(manager *datatable.Manager, guard anvilhttp.GuardBinding[Operator], tokens *token.Tokens[Operator, model.ID[Operator]], clock clock.Clock, quota anvilhttp.Middleware) datatable.RoutesConfig[Operator, Authority] {
	return datatable.RoutesConfig[Operator, Authority]{
		Manager: manager,
		Guard:   guard,
		Authority: func(context.Context, Operator) (Authority, error) {
			return FromGuard(guard.Guard()), nil
		},
		Tickets: datatable.TokenTickets(tokens),
		Clock:   clock,
		Quota:   quota,
	}
}

// doc-example:end table-routes-config
