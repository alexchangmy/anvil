package catalog

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
)

// CreatorAssignment supplies the creator's key as a User assignment.
// Example: orm.Insert(ctx, db, models.Users.Table, product.CreatorAssignment()).
func (p Product) CreatorAssignment() orm.Assignment[models.User] {
	return orm.Set(models.Users.ID, p.CreatorID)
}
