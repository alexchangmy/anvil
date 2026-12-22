package invalid

import "anvil.test/consumer/localization"

func invalid(key string) { _ = localization.SectionArgsMessage(key) }
