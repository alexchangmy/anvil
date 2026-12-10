package models

import (
	"github.com/alexchangmy/anvil/database/relation"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

type GroupCode string

//anvil:model table=groups var=Groups key=Code identity=false
type Group struct {
	Code    GroupCode `anvil:"member=Code,key-role=primary"`
	Name    string
	OwnerID model.ID[User]
	Owner   relation.One[User]
}

//anvil:model table=memberships var=Memberships key=ID identity=false
type Membership struct {
	ID        string `anvil:"member=ID,key-role=primary"`
	UserID    model.ID[User]
	GroupCode value.Nullable[GroupCode]
	Lookup    string
	Priority  int
	Level     Level
	InviterID value.Nullable[model.ID[User]]
	Inviter   relation.One[User]
}

//anvil:model table=friendships var=Friendships key=ID identity=false
type Friendship struct {
	ID     model.ID[Friendship] `anvil:"member=ID,key-role=primary"`
	FromID model.ID[User]
	ToID   model.ID[User]
	Note   string
}
