// Package scalarqueries exercises typed calculations from an independent consumer.
package scalarqueries

import (
	"github.com/alexchangmy/anvil/decimal"
	"github.com/alexchangmy/anvil/value"
)

type Label string

//anvil:model table=calculation_samples var=Samples key=ID identity=false
type Sample struct {
	ID       int `anvil:"member=ID,key-role=primary-number"`
	Quantity int16
	Amount   decimal.Decimal `anvil:"role=number"`
	Score    float32
	Name     Label
	Note     value.Nullable[Label]
	Tax      value.Nullable[decimal.Decimal] `anvil:"role=number"`
}

type Calculation struct {
	ID            int
	Caption       string
	LineTotal     decimal.Decimal
	AmountWithTax value.Nullable[decimal.Decimal]
}
