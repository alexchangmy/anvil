// Package framequeries exercises typed numeric and calendar window distances.
package framequeries

import (
	"time"

	"github.com/alexchangmy/anvil/decimal"
	"github.com/alexchangmy/anvil/temporal"
	"github.com/alexchangmy/anvil/value"
)

//anvil:model table=frame_samples var=Samples key=ID identity=false
type Sample struct {
	ID     int `anvil:"member=ID,key-role=primary-number"`
	Band   int16
	Amount decimal.Decimal `anvil:"role=number"`
	Score  value.Nullable[float32]
	At     time.Time
	Date   temporal.Date
	Local  temporal.LocalDateTime
	Clock  temporal.Time
}
