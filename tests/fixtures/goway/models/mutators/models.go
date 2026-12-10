package mutators

import (
	"anvil.test/goway/coremodels"

	"github.com/alexchangmy/anvil/value"
)

// Member exercises typed input binding and explicit accessors.
//
//anvil:model table=mutator_members var=Members key=ID identity=false
type Member struct {
	ID      int64
	Email   coremodels.StoredEmail                 `anvil:"column=contact_email,input=coremodels.EmailInput"`
	Note    value.Nullable[coremodels.StoredLabel] `anvil:"input=coremodels.LabelInput"`
	Name    string                                 `anvil:"default=database,input=string"`
	Body    coremodels.StoredBody                  `anvil:"input=coremodels.BinaryInput"`
	Enabled bool                                   `anvil:"default=database,role=column"`
}

func (Member) MutateEmail(v coremodels.EmailInput) (coremodels.StoredEmail, error) {
	return coremodels.NormalizeEmail(v)
}
func (Member) MutateNote(v coremodels.LabelInput) (coremodels.StoredLabel, error) {
	return coremodels.NormalizeLabel(v)
}
func (Member) MutateName(v string) (string, error) { return coremodels.NormalizeName(v) }
func (Member) MutateBody(v coremodels.BinaryInput) (coremodels.StoredBody, error) {
	return coremodels.NormalizeBody(v)
}
func (m Member) AccessEmail() (coremodels.EmailLink, error) {
	return coremodels.EmailLink("mailto:" + string(m.Email)), nil
}
func (m Member) AccessNote() (value.Nullable[coremodels.DisplayLabel], error) {
	return coremodels.DisplayNote(m.Note)
}
