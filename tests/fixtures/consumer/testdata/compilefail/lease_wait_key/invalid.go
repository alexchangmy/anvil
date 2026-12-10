package invalid

import (
	"anvil.test/consumer/coordination"
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/model"
	"time"
)

func wrong(l coordination.MemberLeases, id model.ID[models.User]) {
	_, _, _ = l.Acquire(context.Background(), id, time.Second, time.Second)
}
