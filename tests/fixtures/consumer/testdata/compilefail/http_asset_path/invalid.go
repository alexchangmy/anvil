package invalid

import (
	"anvil.test/consumer/models"
	h "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
)

func wrong(m h.AssetMount, id model.ID[models.User]) { m.URL(id) }
