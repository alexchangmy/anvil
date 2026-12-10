package invalid

import (
	"anvil.test/consumer/messaging"
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/model"
)

func wrong(t messaging.MemberChanges, id model.ID[models.User]) {
	_, _ = t.Subscribe(context.Background(), id)
}
