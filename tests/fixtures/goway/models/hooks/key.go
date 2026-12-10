package hooks

import (
	"time"

	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

// KeyedMember retains model-owned keys on restore and force deletion.
//
//anvil:model table=hook_keyed_members var=KeyedMembers key=ID identity=false
type KeyedMember struct {
	ID        model.ID[KeyedMember]
	DeletedAt value.Nullable[time.Time] `anvil:"role=soft-delete"`
}
