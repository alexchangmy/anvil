package modelguide

import (
	"context"
	"strings"
	"time"

	"github.com/alexchangmy/anvil/attachments"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/fault"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/translations"
	"github.com/alexchangmy/anvil/value"
)

type SlugInput struct{ Text string }

//anvil:model table=guide_articles var=Articles key=ID hooks=articleHooks
type Article struct {
	ID        model.ID[Article]
	Slug      string `anvil:"input=SlugInput"`
	Revision  int
	DeletedAt value.Nullable[time.Time] `anvil:"role=soft-delete"`
	Title     translations.Text
	Cover     attachments.One[Article]
}

func (Article) MutateSlug(input SlugInput) (string, error) {
	return strings.ToLower(strings.TrimSpace(input.Text)), nil
}

func articleHooks() orm.Hooks[Article] {
	return orm.Hooks[Article]{Deleting: func(_ context.Context, _ *database.Tx, article Article) error {
		if article.Slug == "protected" {
			return fault.Conflict
		}
		return nil
	}}
}
