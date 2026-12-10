package invalid

import (
	"anvil.test/goway/integrations"
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/http/pagination"
)

func wrong() {
	_, _ = pagination.MapCursorPage[models.User, integrations.Response](context.Background(), orm.CursorPage[models.Order]{}, integrations.Present)
}
