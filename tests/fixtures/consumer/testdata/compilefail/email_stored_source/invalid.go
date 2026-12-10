package invalid

import "github.com/alexchangmy/anvil/email"

func invalid(message email.Message) {
	_, _ = message.AttachStored("/tmp/document.txt")
}
