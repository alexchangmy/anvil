package invalid

import (
	"anvil.test/consumer/startupconfig"
	"github.com/alexchangmy/anvil/config"
)

type Other struct{ Port startupconfig.Port }

var _ config.Override[Other] = startupconfig.SettingsConfigKeys().HTTP.Port.Set(9000)
