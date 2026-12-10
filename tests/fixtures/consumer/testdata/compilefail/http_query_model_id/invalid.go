package invalid

import (
	"anvil.test/consumer/httpquery"
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/model"
)

var _ = httpquery.SearchInput{User: model.ID[models.Order]{}}
