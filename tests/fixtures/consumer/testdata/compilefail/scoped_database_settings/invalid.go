package invalid

import (
	"github.com/alexchangmy/anvil/application"
	"github.com/alexchangmy/anvil/infrastructure"
)

func bad(s application.Settings) { _, _ = s.WithDatabaseScopes(infrastructure.Settings{}) }
