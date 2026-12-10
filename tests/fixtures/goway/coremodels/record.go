// Package coremodels exercises production column declarations without changing the golden schema.
package coremodels

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/auth/challenge"
	"github.com/alexchangmy/anvil/database/codec"

	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/outbox"
	"github.com/alexchangmy/anvil/temporal"
	"github.com/alexchangmy/anvil/value"
)

type Code string
type Event struct{}
type Preferences struct {
	Theme string `json:"theme"`
}
type Payload []byte

//anvil:model table=core_records var=Records key=Code identity=false
type Record struct {
	Code          Code `anvil:"codec=codeCodec,member=Code,key-role=lookup"`
	Settings      value.JSON[Preferences]
	MaybeSettings value.Nullable[value.JSON[Preferences]]
	Period        temporal.Interval
	MaybePeriod   value.Nullable[temporal.Interval]
	Body          Payload
	MaybeBody     value.Nullable[Payload]
	ForeignID     model.ID[models.User]
	Revision      challenge.Revision[Record]
	MessageID     outbox.ID[Event]
	Status        models.Status
}

//anvil:model table=core_durations var=Durations key=Period identity=false
type Duration struct {
	Period temporal.Interval `anvil:"codec=intervalCodec,member=Period"`
	Label  string
}

func codeCodec() codec.Codec[Code]                  { return codec.String[Code]() }
func intervalCodec() codec.Codec[temporal.Interval] { return codec.Interval() }
