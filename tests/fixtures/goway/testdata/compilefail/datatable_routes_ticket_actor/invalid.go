package compilefail

import (
	"anvil.test/goway/models/identity"
	"github.com/alexchangmy/anvil/auth/token"
	"github.com/alexchangmy/anvil/datatable"
	"github.com/alexchangmy/anvil/model"
)

type admin struct{ ID int }
type authority struct{ Tenant int }

var otherTokens *token.Tokens[identity.Member, model.ID[identity.Member]]
var _ = datatable.RoutesConfig[admin, authority]{Tickets: datatable.TokenTickets(otherTokens)}
