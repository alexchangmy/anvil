// Package httpdto proves generated JSON contracts from a separate consumer.
package httpdto

import (
	"anvil.test/consumer/models"

	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

// doc-example:begin patch-presence

//anvil:dto http=body
type UpdateUser struct {
	Email    value.Optional[string]                 `json:"email,omitzero"`
	Nickname value.Optional[value.Nullable[string]] `json:"nickname,omitzero"`
	State    value.Optional[models.Status]          `json:"state,omitzero"`
}

// doc-example:end patch-presence

// doc-example:begin user-response-contract

//anvil:dto http=response
type UserResponse struct {
	ID    model.ID[models.User] `json:"id"`
	Email string                `json:"email"`
	State models.Status         `json:"state"`
}

// doc-example:end user-response-contract

//anvil:dto
type OrderResponse struct {
	ID      model.ID[models.Order] `json:"id"`
	BuyerID model.ID[models.User]  `json:"buyer_id"`
}
