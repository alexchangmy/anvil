package idempotenthttp

import (
	"github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
)

//anvil:dto
type OrderExistsDetails struct {
	ExistingOrderID model.ID[Order] `json:"existing_order_id"`
	CurrentName     string          `json:"current_name"`
}

var OrderExists = http.DefineErrorDetails("order_exists", 409, "The order already exists.", OrderExistsDetailsJSON())
