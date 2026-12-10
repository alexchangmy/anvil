// Package recursivequeries declares a natural-key hierarchy for framework acceptance.
package recursivequeries

import "github.com/alexchangmy/anvil/value"

type NodeCode string

//anvil:model table=nodes var=Nodes key=Code identity=false
type Node struct {
	Code   NodeCode                 `anvil:"member=Code,key-role=primary-text"`
	Parent value.Nullable[NodeCode] `anvil:"column=parent_code"`
	Name   string
}
