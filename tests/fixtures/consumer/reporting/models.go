// Package reporting exercises generated report contracts through public APIs.
package reporting

import (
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

//anvil:model table=report_operators var=OperatorModels key=ID identity=false
type Operator struct {
	ID        model.ID[Operator]
	TenantID  int64
	Active    bool `anvil:"role=column"`
	CanView   bool `anvil:"role=column"`
	CanExport bool `anvil:"role=column"`
}

//anvil:model table=report_members var=MemberModels key=ID identity=false
type Member struct {
	ID        model.ID[Member] `anvil:"member=ID,key-role=primary"`
	TenantID  int64
	Name      string
	Nickname  value.Nullable[string]
	State     State
	Balance   decimal.Decimal                   `anvil:"role=number"`
	DeletedAt value.Nullable[temporal.DateTime] `anvil:"role=soft-delete"`
	Orders    relation.Many[Order]
}

//anvil:model table=report_orders var=OrderModels key=ID identity=false
type Order struct {
	ID        model.ID[Order] `anvil:"member=ID,key-role=primary"`
	TenantID  int64
	MemberID  model.ID[Member]
	Label     string
	Amount    decimal.Decimal                   `anvil:"role=number"`
	DeletedAt value.Nullable[temporal.DateTime] `anvil:"role=soft-delete"`
	Member    relation.One[Member]
}

// Ordinary DTO declarations own JSON and validation; each datatable declaration owns its SQL selections.

// doc-example:begin datatable

//anvil:dto role=row
type MemberRow struct {
	ID model.ID[Member] `json:"id"`
	// Display name selected for the member report.
	Name     string                 `json:"name"`
	Nickname value.Nullable[string] `json:"nickname"`
	State    State                  `json:"state"`
	Balance  decimal.Decimal        `json:"balance"`
}

// doc-example:end datatable

//anvil:dto role=row
type OrderRow struct {
	ID         model.ID[Order] `json:"id"`
	MemberName string          `json:"memberName"`
	Label      string          `json:"label"`
	Amount     decimal.Decimal `json:"amount"`
}

//anvil:dto role=row
type MemberTotal struct {
	MemberID model.ID[Member]                `json:"memberId"`
	Count    int64                           `json:"count"`
	Total    value.Nullable[decimal.Decimal] `json:"total"`
}
