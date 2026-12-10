package invalid

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/multifactor"
	"github.com/alexchangmy/anvil/auth/mfa"
	"github.com/alexchangmy/anvil/model"
)

func invalid(f *multifactor.Factors) {
	_, _ = f.WithObserver(mfa.Observer[models.User, model.ID[models.User]]{})
}
