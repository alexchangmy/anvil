package reports

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/decimal"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

type UserOrderStats struct {
	ID     model.ID[models.User]
	Email  string
	Total  value.Nullable[decimal.Decimal]
	Orders value.Nullable[int64]
}

type ScalarReport struct {
	ID       model.ID[models.User]
	BuyerID  value.Nullable[model.ID[models.User]]
	Nickname value.Nullable[string]
	Orders   value.Nullable[int64]
}
