package invalid

import (
	"anvil.test/consumer/localization"
	"context"
	"github.com/alexchangmy/anvil/i18n"
)

func invalid(c *i18n.Catalog) {
	_, _ = localization.WelcomeArgsMessage().Format(context.Background(), c, "en", localization.CartArgs{})
}
