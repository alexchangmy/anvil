package invalid

import (
	"anvil.test/goway/models/sensitive"
	"github.com/alexchangmy/anvil/database/encrypted"
	"github.com/alexchangmy/anvil/http/modelbinding"
)

var _ = modelbinding.ByColumn(nil, sensitive.Vaults.Query(), sensitive.Vaults.Token, func(encrypted.Text) encrypted.Text { return encrypted.NewText("x") })
