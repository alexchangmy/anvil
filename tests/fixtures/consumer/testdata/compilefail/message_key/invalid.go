package invalid

import (
	"anvil.test/consumer/localization"
	"github.com/alexchangmy/anvil/i18n/message"
)

func invalid(key string) { _ = message.Define(key, localization.WelcomeArgsJSON(), message.Options{}) }
