package codec_owner

import (
	m "anvil.test/goway/models"
	codec "github.com/alexchangmy/anvil/database/codec"
	model "github.com/alexchangmy/anvil/model"
)

var id model.ID[m.Order]
var _ = codec.ID[m.User]().Scan(&id)
