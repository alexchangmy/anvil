// Package productionprofile is a small measurement fixture, not a starter app.
package productionprofile

import (
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

//anvil:model table=profile_records var=Records key=ID identity=false
type Record struct {
	ID      model.ID[Record] `anvil:"member=ID"`
	Name    string
	Active  bool `anvil:"role=column"`
	Score   int64
	Payload []byte
	Note    value.Nullable[string]
	// Measurement harness inserts one field here in its independent copy.
}
