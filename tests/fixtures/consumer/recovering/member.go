package recovering

import (
	"github.com/alexchangmy/anvil/auth/challenge"
	"github.com/alexchangmy/anvil/auth/password"
	"github.com/alexchangmy/anvil/model"
)

// Member is an independent recovery consumer fixture, not a starter app.
//
//anvil:model table=recovery_members var=MemberRecords key=ID identity=false hooks=memberHooks
type Member struct {
	ID    model.ID[Member]
	Email string
	// EmailRevision is managed by ormMemberHooks. It changes with Email and is never
	// restored with an old address; DTOs should not expose this persistence value.
	EmailRevision challenge.Revision[Member] `anvil:"role=column"`
	Password      password.Hash
	EmailVerified bool `anvil:"role=column"`
	Enabled       bool `anvil:"role=column"`
}
