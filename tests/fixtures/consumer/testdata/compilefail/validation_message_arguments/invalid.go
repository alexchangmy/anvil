package invalid

import (
	"anvil.test/consumer/localization"
	"github.com/alexchangmy/anvil/validation"
)

var _ = validation.WithTranslation(validation.NonBlank[string](), localization.RuleArgsMessage(), localization.WelcomeArgs{})
