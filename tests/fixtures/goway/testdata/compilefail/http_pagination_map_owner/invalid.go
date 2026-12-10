package invalid

import (
	"anvil.test/goway/integrations"
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/http/pagination"
)

func wrong() {
	_, _ = pagination.MapPage[models.User, integrations.Response](context.Background(), orm.PageResult[models.Order]{}, integrations.Present)
}
