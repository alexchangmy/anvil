package invalid

import (
	"anvil.test/consumer/httpdto"
	"anvil.test/consumer/httppagination"
	"context"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/http/pagination"
)

var _ = pagination.Handle(httppagination.List, func(context.Context, httppagination.ListRequest) (orm.PageResult[httpdto.UserResponse], error) {
	return orm.PageResult[httpdto.UserResponse]{}, nil
})
