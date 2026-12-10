package compilefail

import (
	"anvil.test/consumer/background"
	"context"
)

func invalid() {
	_, _ = background.WelcomeJob.Declare(func(context.Context, background.RemoveExport) error { return nil })
}
