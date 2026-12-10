package invalid

import (
	"anvil.test/consumer/localization"
	"context"
	"github.com/alexchangmy/anvil/i18n"
)

func invalid(c *i18n.Catalog, locale string) {
	_, _ = localization.WelcomeArgsMessage().Format(context.Background(), c, locale, localization.WelcomeArgs{})
}
