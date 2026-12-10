package invalid

import "github.com/alexchangmy/anvil/contract"

type First string
type Second string

var _ = contract.JSONType[First]("app.First", func() contract.JSON[Second] {
	return contract.JSON[Second]{}
})
