// Package modelguide supplies complete generated declarations for the guides.
package modelguide

import (
	"time"

	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/decimal"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

//anvil:model table=guide_products var=Products key=ID
type Product struct {
	ID        model.ID[Product]
	OwnerID   model.ID[models.User]
	Status    models.Status
	Price     decimal.Decimal                 `anvil:"role=number"`
	Discount  value.Nullable[decimal.Decimal] `anvil:"role=number"`
	CreatedAt time.Time                       `anvil:"role=created-at"`
	UpdatedAt time.Time                       `anvil:"role=updated-at"`
}
