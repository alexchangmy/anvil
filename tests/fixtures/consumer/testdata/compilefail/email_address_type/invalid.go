package compilefail

import "github.com/alexchangmy/anvil/email"

func invalid(from string, recipient email.Address) { _ = email.NewMessage(from, "Subject", recipient) }
