package codec_value

import (
	c "anvil.test/goway/coremodels"
	codec "github.com/alexchangmy/anvil/database/codec"
)

var _, _ = codec.String[c.Code]().Bind(42)
