package invalid

import "github.com/alexchangmy/anvil/validation"

import "anvil.test/consumer/localization"

func invalid(key string) {
	_ = validation.WithLabelKey(localization.WelcomeArgsValidationFields().Name, key)
}
