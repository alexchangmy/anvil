package invalid

import (
	"anvil.test/consumer/models"
	http "github.com/alexchangmy/anvil/http"
)

func invalid() { _ = http.AllOf[models.User](http.ActorMiddleware[models.User]()) }
