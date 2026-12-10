package developeroperations

import (
	"anvil.test/consumer/caching"

	"github.com/alexchangmy/anvil/application"
	"github.com/alexchangmy/anvil/cache"
)

// doc-example:begin named-cache
func NamedProfiles(services application.Services, name cache.StoreName) (caching.Profiles, error) {
	store, err := services.Caches.Store(name)
	if err != nil {
		return caching.Profiles{}, err
	}
	return caching.Bind(store)
}

// doc-example:end named-cache
