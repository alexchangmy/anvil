package models

import (
	"github.com/alexchangmy/anvil/decimal"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

//anvil:model table=measurements var=Measurements key=ID identity=false
type Measurement struct {
	ID     model.ID[Measurement] `anvil:"member=ID,key-role=primary"`
	UserID model.ID[User]
	Amount value.Nullable[decimal.Decimal] `anvil:"role=number"`
	Score  value.Nullable[float64]
	Label  string
}
