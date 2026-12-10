// Package inputqueries exercises distinct mutation inputs through typed ORM assignments.
package inputqueries

import (
	"errors"
	"strings"

	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

type EmailInput struct{ Address string }
type StoredEmail string
type EmailLink string
type LabelInput struct{ Text string }
type StoredLabel string

var Veto = errors.New("input fixture veto")

//anvil:model table=input_members var=Members key=ID identity=false hooks=memberHooks
type Member struct {
	ID model.ID[Member]
	// Email stores the normalized address in contact_email.
	// Custom setter: MutateEmail accepts EmailInput; Custom getter: AccessEmail returns EmailLink.
	Email StoredEmail                 `anvil:"column=contact_email,input=EmailInput"`
	Note  value.Nullable[StoredLabel] `anvil:"input=LabelInput"`
}

func (Member) MutateEmail(input EmailInput) (StoredEmail, error) {
	if input.Address == "reject" {
		return "", Veto
	}
	return StoredEmail(strings.ToLower(strings.TrimSpace(input.Address))), nil
}

func (Member) MutateNote(input LabelInput) (StoredLabel, error) {
	return StoredLabel(strings.TrimSpace(input.Text)), nil
}

func (member Member) AccessEmail() (EmailLink, error) {
	return EmailLink("mailto:" + string(member.Email)), nil
}
