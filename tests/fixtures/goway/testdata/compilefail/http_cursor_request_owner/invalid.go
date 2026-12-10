package invalid

import (
	"anvil.test/goway/integrations"
	"anvil.test/goway/models"
	"context"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/pagination"
)

var _ = pagination.Handle(integrations.Cursor, func(context.Context, pagination.CursorRequest[anvilhttp.NoPath, integrations.Filters, models.Order]) (integrations.CursorResult, error) {
	return integrations.CursorResult{}, nil
})
