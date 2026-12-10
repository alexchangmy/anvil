package ses

import (
	"github.com/alexchangmy/anvil/cloud/credentials"
	"github.com/alexchangmy/anvil/internal/awscredentials"
)

// WithCredentials borrows a framework provider shared with other cloud adapters.
func (c Config) WithCredentials(provider credentials.Provider) Config {
	if provider == nil {
		c.Credentials = nil
	} else {
		c.Credentials = awscredentials.Adapter{Provider: provider}
	}
	return c
}
