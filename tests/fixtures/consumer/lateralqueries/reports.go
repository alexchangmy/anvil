package lateralqueries

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

type UserOrder struct {
	UserID  model.ID[models.User]
	OrderID value.Nullable[model.ID[models.Order]]
	Total   value.Nullable[int64]
}

type RankedOrder struct {
	ID    model.ID[models.Order]
	Total int64
	Rank  int64
}
