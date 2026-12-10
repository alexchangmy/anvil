// Package catalog exercises generated dependencies across consumer packages.
package catalog

import (
	"anvil.test/consumer/catalog/status"
	"anvil.test/consumer/models"

	"github.com/alexchangmy/anvil/database/relation"
	"github.com/alexchangmy/anvil/model"
)

//anvil:model table=products var=Products key=Code identity=false
type Product struct {
	Code      string `anvil:"member=Code,key-role=primary"`
	Status    status.Status
	CreatorID model.ID[models.User]
	Creator   relation.One[models.User]
}
