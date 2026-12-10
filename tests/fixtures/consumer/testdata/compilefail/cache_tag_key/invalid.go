package invalid

import (
	"anvil.test/consumer/caching"
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/model"
)

func wrong(tags caching.MemberTags, id model.ID[models.User]) { _ = tags.For(id) }
