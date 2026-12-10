package invalid

import (
	"github.com/alexchangmy/anvil/database/codec"
	"github.com/alexchangmy/anvil/database/lifecycle"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

var _ model.ID[struct{}]
var _, _ = lifecycle.CompareField(codec.Nullable(codec.String[string]()), value.Set("before"), value.Set(value.Null[string]()), true)
