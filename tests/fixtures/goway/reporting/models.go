// Package reporting exercises the typed join and projection pipeline.
package reporting

import (
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/relation"
	"github.com/alexchangmy/anvil/decimal"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/temporal"
	"github.com/alexchangmy/anvil/value"
)

//anvil:enum
type State string

const (
	Active   State = "active"
	Disabled State = "disabled"
)

//anvil:model table=report_members var=Members key=ID identity=false
type Member struct {
	ID        model.ID[Member] `anvil:"member=ID"`
	TenantID  int64
	Name      string
	Nickname  value.Nullable[string]
	State     State
	Balance   decimal.Decimal                   `anvil:"role=number"`
	DeletedAt value.Nullable[temporal.DateTime] `anvil:"role=soft-delete"`
	Orders    relation.Many[Order]
}

//anvil:model table=report_orders var=Orders key=ID identity=false
type Order struct {
	ID        model.ID[Order] `anvil:"member=ID"`
	TenantID  int64
	MemberID  model.ID[Member]
	Label     string
	Amount    decimal.Decimal                   `anvil:"role=number"`
	DeletedAt value.Nullable[temporal.DateTime] `anvil:"role=soft-delete"`
	Member    relation.One[Member]
}

var OrderRelations = struct{ Member orm.BelongsTo[Order, Member] }{orm.BelongsToOf(Orders.Member, Orders.MemberID, Members.ID)}
