package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/attachments"
)

type Article struct{ ID int64 }
type Other struct{ ID int64 }

func invalid(slot attachments.OneHandle[Article, int64], files []attachments.FileSource) {
	_, _ = attachments.AddFilesTo(context.Background(), slot, Article{}, files)
}
