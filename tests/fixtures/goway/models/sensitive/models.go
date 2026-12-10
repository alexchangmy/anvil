// Package sensitive is the independent consumer for stored secrets and hashes.
package sensitive

import (
	"github.com/alexchangmy/anvil/auth/password"
	"github.com/alexchangmy/anvil/database/encrypted"

	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

type Settings struct {
	Region string `json:"region"`
}

//anvil:model table=sensitive_vaults var=Vaults key=ID identity=false
type Vault struct {
	ID       model.ID[Vault]
	Token    encrypted.Text
	Backup   value.Nullable[encrypted.Text]
	Settings encrypted.JSON[Settings]
	Optional value.Nullable[encrypted.JSON[Settings]]
}

//anvil:model table=sensitive_accounts var=Accounts key=ID identity=false
type Account struct {
	ID     model.ID[Account]
	Digest password.Hash
	Backup value.Nullable[password.Hash]
}
