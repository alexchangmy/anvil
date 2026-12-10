package invalid

import (
	"github.com/alexchangmy/anvil/email"
	"github.com/alexchangmy/anvil/httpclient"
)

func invalid(clients *httpclient.Clients, name email.MailerName) { _, _ = clients.Client(name) }
