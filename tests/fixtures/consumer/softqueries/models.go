// Package softqueries exercises soft-delete lifecycle and relation visibility.
package softqueries

import (
	"strings"
	"time"

	"github.com/alexchangmy/anvil/database/relation"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/temporal"
	"github.com/alexchangmy/anvil/value"
)

//anvil:model table=soft_members var=Members key=ID hooks=ormMemberHooks identity=false
type Member struct {
	ID        model.ID[Member]
	Name      string                           `anvil:"input=string"`
	ParentID  value.Nullable[model.ID[Member]] `anvil:"role=column"`
	CreatedAt time.Time                        `anvil:"role=created-at"`
	UpdatedAt temporal.DateTime                `anvil:"role=updated-at"`
	// DeletedAt stores the row visibility timestamp in removed_on.
	// Managed soft-delete timestamp: Delete sets it and Restore clears it.
	// Custom getter: AccessDeletedAt reports whether the stored timestamp is present.
	DeletedAt  value.Nullable[time.Time] `anvil:"column=removed_on,role=soft-delete"`
	Parent     relation.One[Member]
	Children   relation.Many[Member]
	Groups     relation.Through[Group, Membership]
	ChildCount relation.Value[int64]
	GroupCount relation.Value[int64]
}

func (Member) MutateName(name string) (string, error) {
	return strings.ToLower(strings.TrimSpace(name)), nil
}
func (m Member) AccessDeletedAt() (bool, error) { return !m.DeletedAt.IsNull(), nil }

type GroupCode string

//anvil:model table=soft_groups var=Groups key=Code identity=false
type Group struct {
	Code GroupCode
	// Name selects the stored group name. Example: orm.Eq(Groups.Name, "reserved").
	Name string
	// DeletedAt controls soft-delete visibility. Delete sets it and Restore clears it.
	// Example: Groups.Query().WithTrashed().
	DeletedAt value.Nullable[temporal.DateTime] `anvil:"role=soft-delete"`
}

//anvil:model table=soft_memberships var=Memberships key=ID identity=false
type Membership struct {
	ID        model.ID[Membership]
	MemberID  model.ID[Member] `anvil:"role=column"`
	GroupCode GroupCode
	DeletedAt value.Nullable[time.Time] `anvil:"role=soft-delete"`
}

type MemberLabel struct {
	ID   model.ID[Member]
	Name string
}
