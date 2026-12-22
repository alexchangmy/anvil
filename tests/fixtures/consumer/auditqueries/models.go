// Package auditqueries is an independent consumer of generated model auditing.
package auditqueries

import (
	"strings"

	"github.com/alexchangmy/anvil/decimal"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/temporal"
	"github.com/alexchangmy/anvil/value"
)

type Preferences struct {
	Theme    string `json:"theme"`
	APIToken string `json:"apiToken"`
}

//anvil:model table=audited_accounts var=Accounts key=ID identity=false hooks=ormAccountHooks
type Account struct {
	ID model.ID[Account]
	// Email stores the normalized address used by audit snapshots.
	// MutateEmail normalizes input; AccessEmail returns display text without changing storage.
	Email        string `anvil:"input=string"`
	PasswordHash string
	Note         value.Nullable[string]
	Balance      decimal.Decimal `anvil:"role=number"`
	Preferences  value.JSON[Preferences]
	CreatedAt    temporal.DateTime                 `anvil:"role=created-at"`
	UpdatedAt    temporal.DateTime                 `anvil:"role=updated-at"`
	DeletedAt    value.Nullable[temporal.DateTime] `anvil:"role=soft-delete"`
}

func (Account) MutateEmail(input string) (string, error) {
	return strings.ToLower(strings.TrimSpace(input)), nil
}
func (a Account) AccessEmail() (string, error) { return "display:" + a.Email, nil }

// This acceptance trap ensures auditing never serializes a model as a DTO.
func (Account) MarshalJSON() ([]byte, error) { panic("model presentation must not own audit storage") }

type LabelCode string

//anvil:model table=audited_labels var=Labels key=Code identity=false
type Label struct {
	Code LabelCode
	Name string
}

// Labels demonstrate that stored natural keys, not presentation methods, own
// audit subjects. audit.ModelHistory must keep the concrete LabelCode type.
func (LabelCode) MarshalJSON() ([]byte, error) { panic("stored audit key must use its database codec") }
