package compilefail

import (
	"anvil.test/consumer/mailing"
	"context"
	"github.com/alexchangmy/anvil/email"
)

type Other struct{ Name string }

func invalid(t email.Template[mailing.Welcome]) { _, _ = t.Render(context.Background(), Other{}) }
