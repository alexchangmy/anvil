// Package temporalqueries exercises typed SQL date, time and instant operations.
package temporalqueries

import (
	"time"

	"github.com/alexchangmy/anvil/temporal"
	"github.com/alexchangmy/anvil/value"
)

//anvil:model table=temporal_samples var=Samples key=ID identity=false
type Sample struct {
	ID         int `anvil:"member=ID,key-role=primary-number"`
	Millis     int64
	At         time.Time
	Instant    temporal.DateTime
	Date       temporal.Date
	Local      temporal.LocalDateTime
	Clock      temporal.Time
	MaybeAt    value.Nullable[time.Time]
	MaybeDate  value.Nullable[temporal.Date]
	MaybeLocal value.Nullable[temporal.LocalDateTime]
	MaybeClock value.Nullable[temporal.Time]
}

type CalendarSummary struct {
	Year   int64
	Rows   int64
	Latest value.Nullable[temporal.Date]
}
