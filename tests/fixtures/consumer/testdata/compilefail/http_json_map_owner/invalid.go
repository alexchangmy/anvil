package invalid

import "github.com/alexchangmy/anvil/contract"

var _ = contract.JSONMapType[map[int]string]("map", "string", "int", contract.StringJSONKey[string]())
