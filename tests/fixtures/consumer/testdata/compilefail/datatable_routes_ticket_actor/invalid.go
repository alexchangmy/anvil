package compilefail

import (
	"anvil.test/consumer/reporting"
	"github.com/alexchangmy/anvil/auth/token"
	"github.com/alexchangmy/anvil/datatable"
	"github.com/alexchangmy/anvil/model"
)

type admin struct{ ID int }
type authority struct{ Tenant int }

var otherTokens *token.Tokens[reporting.Operator, model.ID[reporting.Operator]]
var _ = datatable.RoutesConfig[admin, authority]{Tickets: datatable.TokenTickets(otherTokens)}
