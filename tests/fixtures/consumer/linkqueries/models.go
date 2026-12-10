// Package linkqueries exercises typed relation writes through pivot lifecycle.
package linkqueries

import (
	"strings"
	"time"

	"github.com/alexchangmy/anvil/database/relation"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/temporal"
	"github.com/alexchangmy/anvil/value"
)

//anvil:model table=link_members var=Members key=ID identity=false retrieval=memberRetrievalHooks
type Member struct {
	ID          model.ID[Member] `anvil:"member=ID,key-role=primary"`
	Name        string
	Alias       value.Nullable[string]
	DeletedAt   value.Nullable[time.Time] `anvil:"role=soft-delete"`
	Groups      relation.Through[Group, Membership]
	NamedGroups relation.Through[Group, NaturalLink]
	AliasGroups relation.Through[Group, NullableLink]
	Friends     relation.Through[Member, Friendship]
}

type GroupCode string

//anvil:model table=link_groups var=Groups key=Code identity=false retrieval=groupRetrievalHooks
type Group struct {
	Code      GroupCode
	Name      string
	DeletedAt value.Nullable[temporal.DateTime] `anvil:"role=soft-delete"`
}

//anvil:model table=link_memberships var=Memberships key=ID identity=false hooks=membershipHooks
type Membership struct {
	ID        model.ID[Membership]
	MemberID  model.ID[Member] `anvil:"role=column"`
	GroupCode GroupCode
	Role      string                    `anvil:"input=string"`
	CreatedAt time.Time                 `anvil:"role=created-at"`
	UpdatedAt temporal.DateTime         `anvil:"role=updated-at"`
	DeletedAt value.Nullable[time.Time] `anvil:"role=soft-delete"`
}

func (Membership) MutateRole(role string) (string, error) {
	return strings.ToLower(strings.TrimSpace(role)), nil
}

//anvil:model table=link_natural var=NaturalLinks key=ID identity=false
type NaturalLink struct {
	ID         model.ID[NaturalLink]
	MemberName string
	GroupName  string
}

//anvil:model table=link_nullable var=NullableLinks key=ID identity=false
type NullableLink struct {
	ID          model.ID[NullableLink]
	MemberAlias value.Nullable[string]
	GroupName   value.Nullable[string]
}

//anvil:model table=link_friendships var=Friendships key=ID identity=false
type Friendship struct {
	ID     model.ID[Friendship]
	FromID model.ID[Member] `anvil:"role=column"`
	ToID   model.ID[Member] `anvil:"role=column"`
}
