package models

import (
	"github.com/alexchangmy/anvil/decimal"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

// LedgerEntry is a fixture for exact decimal hydration.
//
//anvil:model table=ledger_entries var=LedgerEntries key=ID identity=false
type LedgerEntry struct {
	ID      model.ID[LedgerEntry]           `anvil:"member=ID"`
	Amount  decimal.Decimal                 `anvil:"role=number"`
	Balance value.Nullable[decimal.Decimal] `anvil:"role=number"`
}
