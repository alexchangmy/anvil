package invalid

import (
	"anvil.test/consumer/profiles"
)

func invalid(raw string) { _ = profiles.Localized.ForLocale(raw) }
