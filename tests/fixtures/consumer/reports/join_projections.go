package reports

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

type ReferralRow struct {
	ID                 model.ID[models.User]
	Email              string
	IntroducerID       value.Nullable[model.ID[models.User]]
	IntroducerEmail    value.Nullable[string]
	IntroducerNickname value.Nullable[string]
	IntroducerStatus   value.Nullable[models.Status]
}

type UserPair struct {
	LeftID  value.Nullable[model.ID[models.User]]
	RightID value.Nullable[model.ID[models.User]]
}

type OrderBuyerRow struct {
	OrderID    model.ID[models.Order]
	BuyerID    model.ID[models.User]
	BuyerEmail string
	TotalCents int64
}

type ReferralOrderRow struct {
	UserID            model.ID[models.User]
	IntroducerID      value.Nullable[model.ID[models.User]]
	IntroducerOrderID value.Nullable[model.ID[models.Order]]
}

type LocationRow struct {
	CountryCode  models.CountryCode
	LocationCode models.LocationCode
	CountryName  string
}
