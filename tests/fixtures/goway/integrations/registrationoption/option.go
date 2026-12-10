// Package registrationoption measures table registration without application construction.
package registrationoption

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/application"
)

func Option() application.Option {
	return application.WithTables(models.Tables()...)
}
