package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/datatable"
)

func bad(spec datatable.Spec[models.User, struct{}, auth.Guard[models.User]], read auth.Capability[models.Group]) {
	_ = datatable.Restrict(spec, read)
}
