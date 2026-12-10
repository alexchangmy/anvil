package compilefail

import "github.com/alexchangmy/anvil/email"

func invalid(key string) { _ = email.SendOptions{IdempotencyKey: key} }
