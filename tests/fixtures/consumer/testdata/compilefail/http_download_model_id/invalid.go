package invalid

import (
	"anvil.test/consumer/httpdownloads"
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/model"
)

func wrong(documents httpdownloads.Documents, id model.ID[models.Order]) {
	documents.File(context.Background(), id)
}
