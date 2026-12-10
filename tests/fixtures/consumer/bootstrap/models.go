package bootstrap

import "github.com/alexchangmy/anvil/model"

//anvil:model table=bootstrap_members var=Members key=ID identity=false
type Member struct {
	ID   model.ID[Member] `anvil:"member=ID"`
	Name string
}

//anvil:model table=bootstrap_operators var=Operators key=ID identity=false
type Operator struct {
	ID         model.ID[Operator] `anvil:"member=ID"`
	Department string
}
