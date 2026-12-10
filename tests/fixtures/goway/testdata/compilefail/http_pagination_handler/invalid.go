package invalid

import (
	"anvil.test/goway/integrations"
	"context"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/http/pagination"
)

var _ = pagination.Handle(integrations.List, func(context.Context, integrations.Request) (orm.PageResult[int], error) {
	return orm.PageResult[int]{}, nil
})
