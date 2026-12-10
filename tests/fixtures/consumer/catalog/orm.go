package catalog

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var ProductLinks = struct {
	Creator orm.BelongsTo[Product, models.User]
}{orm.BelongsToOf(Products.Creator, Products.CreatorID, models.Users.ID)}
