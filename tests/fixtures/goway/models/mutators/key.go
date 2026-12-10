package mutators

import (
	"github.com/alexchangmy/anvil/model"
)

// KeyRecord exercises a distinct primary-key input.
//
//anvil:model table=input_key_records var=KeyRecords key=ID identity=false
type KeyRecord struct {
	ID    model.ID[KeyRecord] `anvil:"input=FreshID,member=ID,key-role=input"`
	Label string              `anvil:"default=database"`
}
type FreshID struct{ Value model.ID[KeyRecord] }

func (KeyRecord) MutateID(input FreshID) (model.ID[KeyRecord], error) { return input.Value, nil }
