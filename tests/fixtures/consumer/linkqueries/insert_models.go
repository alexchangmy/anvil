package linkqueries

import (
	"strings"
	"time"

	"github.com/alexchangmy/anvil/decimal"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/temporal"
	"github.com/alexchangmy/anvil/value"
)

type ArchiveTagInput struct{ Text string }

//anvil:model table=link_archives var=Archives key=ID identity=false retrieval=archiveRetrievalHooks hooks=archiveHooks
type Archive struct {
	ID        model.ID[Archive] `anvil:"default=database,member=ID,key-role=primary"`
	MemberID  model.ID[Member]  `anvil:"role=column"`
	Name      string
	Alias     value.Nullable[string]
	Tag       string          `anvil:"input=ArchiveTagInput"`
	Counter   int64           `anvil:"default=database"`
	Amount    decimal.Decimal `anvil:"role=number"`
	Payload   value.JSON[[]string]
	CreatedAt time.Time         `anvil:"role=created-at"`
	UpdatedAt temporal.DateTime `anvil:"role=updated-at"`
}

func (Archive) MutateTag(input ArchiveTagInput) (string, error) {
	if input.Text == "reject" {
		return "", ErrVeto
	}
	return strings.ToLower(strings.TrimSpace(input.Text)), nil
}
