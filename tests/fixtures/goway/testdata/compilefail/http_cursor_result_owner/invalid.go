package invalid

import (
	"anvil.test/goway/integrations"
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/http/pagination"
)

var _ = pagination.Handle(integrations.Cursor, func(context.Context, integrations.CursorRequest) (pagination.CursorResult[models.Order, integrations.Response], error) {
	return pagination.CursorResult[models.Order, integrations.Response]{}, nil
})
