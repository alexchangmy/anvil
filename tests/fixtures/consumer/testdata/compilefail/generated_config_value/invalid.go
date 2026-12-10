package invalid

import "anvil.test/consumer/startupconfig"

var _ = startupconfig.SettingsConfigKeys().HTTP.Port.Set("9000")
