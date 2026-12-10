package invalid

import (
	"anvil.test/consumer/mutatorqueries"
	"anvil.test/consumer/redisdata"
	"context"
	"github.com/alexchangmy/anvil/model"
)

func wrong(h redisdata.Profiles, id model.ID[mutatorqueries.Member], field string) {
	_, _, _ = h.Get(context.Background(), id, field)
}
