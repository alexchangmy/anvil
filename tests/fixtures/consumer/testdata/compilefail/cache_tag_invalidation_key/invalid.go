package invalid

import (
	"anvil.test/consumer/caching"
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/model"
)

func wrong(tags caching.MemberTags, id model.ID[models.User]) {
	_ = tags.Invalidate(context.Background(), id)
}
