package invalid

import "anvil.test/consumer/localization"

func invalid(value string) { _, _ = localization.Ready.EnumDescriptor().LabelKey(value) }
