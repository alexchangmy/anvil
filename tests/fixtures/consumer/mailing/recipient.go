package mailing

import "github.com/alexchangmy/anvil/email"

// RecipientRequest demonstrates the same address value in a generated transport
// DTO. Only schema metadata is generated; email owns parsing and validation.
//
//anvil:dto
type RecipientRequest struct {
	Recipient email.Address `json:"recipient"`
}
