package mailing

import (
	"github.com/alexchangmy/anvil/application"
	"github.com/alexchangmy/anvil/email"
)

// doc-example:begin configured-mailer
func ResolveMailer(app *application.App, name email.MailerName) (*email.Mailer, error) {
	return app.Resources().Mailers.Mailer(name)
}

// doc-example:end configured-mailer
