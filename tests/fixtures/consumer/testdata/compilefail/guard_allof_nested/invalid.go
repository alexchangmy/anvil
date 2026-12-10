package invalid

import (
	"anvil.test/consumer/models"
	http "github.com/alexchangmy/anvil/http"
)

func invalid(branch http.GuardAlternative[models.User]) {
	_ = http.AllOf[models.User](http.AnyOf(branch))
}
