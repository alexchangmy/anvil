package invalid

import (
	"anvil.test/consumer/profiles"
	"context"
	"github.com/alexchangmy/anvil/settings"
)

func invalid(manager *settings.Manager, input string) {
	_ = profiles.PageSize.Set(context.Background(), manager, input)
}
