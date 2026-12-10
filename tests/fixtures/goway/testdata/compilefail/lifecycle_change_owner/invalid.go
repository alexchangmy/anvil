package invalid

import (
	"github.com/alexchangmy/anvil/database/codec"
	"github.com/alexchangmy/anvil/database/lifecycle"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

var _ model.ID[struct{}]

type Member struct{}
type Company struct{}

var _, _ = lifecycle.CompareField(codec.ID[Member](), value.Set(model.ID[Company]{}), value.Set(model.ID[Member]{}), true)
