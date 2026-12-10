package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/codec"
)

var invalid, _ = codec.String[models.CountryCode]().Bind(42)
