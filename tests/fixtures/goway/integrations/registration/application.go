package registration

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/application"
)

// Application registers its models before providers can start.
func Application(settings application.Settings) *application.Builder {
	return application.New(settings, application.WithTables(models.Tables()...))
}
