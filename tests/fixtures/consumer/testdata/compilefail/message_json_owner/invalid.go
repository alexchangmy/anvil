package invalid

import (
	"anvil.test/consumer/localization"
	"github.com/alexchangmy/anvil/i18n/message"
)

var _ = message.Define[localization.WelcomeArgs]("welcome", localization.CartArgsJSON(), message.Options{})
