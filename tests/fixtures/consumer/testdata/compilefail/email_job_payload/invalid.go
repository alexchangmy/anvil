package compilefail

import (
	"anvil.test/consumer/mailing"
	"context"
	"github.com/alexchangmy/anvil/email"
)

type Other struct{ Name string }

func invalid(m *email.Mailer) {
	_, _ = mailing.WelcomeEmail.Declare(email.JobHandler(m, func(context.Context, Other) (email.Message, error) { return email.Message{}, nil }))
}
