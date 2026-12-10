package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/contract/manifest"
	"github.com/alexchangmy/anvil/openapi"
	"github.com/alexchangmy/anvil/typescript"
)

func invalid(ctx context.Context, source *manifest.Manifest) {
	_, _ = typescript.Generate(ctx, source, openapi.Options{})
}
