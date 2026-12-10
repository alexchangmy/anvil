package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/relation"
)

var invalid = relation.Link[models.Group, models.Membership]{Model: models.Group{}, Pivot: models.Friendship{}}
