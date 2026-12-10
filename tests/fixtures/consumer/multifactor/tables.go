package multifactor

import (
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/model"
)

// AccountIdentity preserves reference wire identity and key ownership. Example: AccountIdentity.ReferenceOf(account).
var AccountIdentity = orm.IdentityOf(AccountRecords.Table, AccountRecords.Key())

// Tables publishes the account declaration. Example: orm.Check(Tables()...).
func Tables() []orm.CheckedTable { return []orm.CheckedTable{AccountRecords} }

// AnvilIdentity implements the concrete authentication subject contract.
// Example: identity, err := account.AnvilIdentity().
func (account Account) AnvilIdentity() (model.Identity, error) {
	return AccountIdentity.ReferenceOf(account).Identity()
}
