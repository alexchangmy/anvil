package models

import (
	"github.com/alexchangmy/anvil/database/relation"
	"github.com/alexchangmy/anvil/model"
)

// Order is a persisted customer order.
//
//anvil:model table=orders var=Orders key=ID identity=false
type Order struct {
	ID         model.ID[Order] `anvil:"member=ID"`
	BuyerID    model.ID[User]
	TotalCents int64
	Buyer      relation.One[User]
}
