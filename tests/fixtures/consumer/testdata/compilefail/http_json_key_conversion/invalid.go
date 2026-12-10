package invalid

import "github.com/alexchangmy/anvil/contract"

type First string
type Second string

var _ = contract.JSONKey[First](contract.StringJSONKey[Second]())
