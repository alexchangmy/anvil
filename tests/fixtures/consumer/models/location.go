package models

import "github.com/alexchangmy/anvil/database/relation"

type LocationCode string

//anvil:model table=locations var=Locations key=Code identity=false
type Location struct {
	Code        LocationCode `anvil:"member=Code,key-role=primary"`
	CountryCode CountryCode
	Country     relation.One[Country]
}
