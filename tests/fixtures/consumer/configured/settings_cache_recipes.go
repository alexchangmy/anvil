package configured

import (
	"time"

	"github.com/alexchangmy/anvil/extensions"
	"github.com/alexchangmy/anvil/settings"
)

func cachedSiteName(store *extensions.Store) (*settings.Manager, error) {
	// doc-example:begin cache-site-name
	return settings.New(store,
		SiteName.RegistrationWith(settings.Options[string]{Cache: 30 * time.Second}))
	// doc-example:end cache-site-name
}
