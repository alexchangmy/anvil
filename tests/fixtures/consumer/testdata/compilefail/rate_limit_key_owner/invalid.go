package invalid

import (
	"anvil.test/consumer/limiting"
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/model"
)

func wrong(l limiting.MemberLimiter, id model.ID[models.User]) {
	_, _ = l.Allow(context.Background(), id)
}
