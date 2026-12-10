package invalid

import (
	"github.com/alexchangmy/anvil/application"
	"github.com/alexchangmy/anvil/i18n"
)

var _ = application.SettingsConfigKeys().TimeZone.Set(i18n.LocaleID("en"))
