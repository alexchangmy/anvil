package models

import (
	"github.com/alexchangmy/anvil/decimal"
	"github.com/alexchangmy/anvil/value"
)

type RecordKey int64

// WriteRecord exercises database defaults through its generated table.
//
//anvil:model table=write_records var=WriteRecords key=Code identity=false
type WriteRecord struct {
	Code    RecordKey `anvil:"default=database,member=Code"`
	Name    string
	Enabled bool `anvil:"default=database,role=column"`
	Note    value.Nullable[string]
	Amount  decimal.Decimal `anvil:"default=database,role=number"`
}
