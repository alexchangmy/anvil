package invalid

import "github.com/alexchangmy/anvil/model"

type first struct{}
type second struct{}

var _ = model.ID[second](model.ID[first]{})
