package models

import (
	"github.com/alexchangmy/anvil/database/relation"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/temporal"
	"github.com/alexchangmy/anvil/value"
)

// Status is the fixture's generated string enum.
//
//anvil:enum
type Status string

const (
	StatusActive   Status = "active"
	StatusDisabled Status = "disabled"
)

// Level is the fixture's generated numeric enum.
//
//anvil:enum
type Level uint8

const (
	LevelBasic    Level = 1
	LevelAdvanced Level = 2
)

// User keeps every persisted field of the original fixture, in source order.
//
//anvil:model table=users var=Users key=ID identity=false
type User struct {
	ID           model.ID[User] `anvil:"member=ID"`
	Email        string         `anvil:"column=email_address"`
	Age          int
	Nickname     value.Nullable[string]
	Status       Status
	Level        Level
	Birthday     value.Nullable[temporal.Date]
	IntroducerID value.Nullable[model.ID[User]]
	Introducer   relation.One[User]
	Orders       relation.Many[Order]
}
