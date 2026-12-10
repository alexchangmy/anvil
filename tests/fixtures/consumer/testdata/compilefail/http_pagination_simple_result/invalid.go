package invalid

import (
	"anvil.test/consumer/httppagination"
	"context"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/http/pagination"
)

var _ = pagination.Handle(httppagination.List, func(context.Context, httppagination.ListRequest) (orm.SimplePage[httppagination.MemberResponse], error) {
	return orm.SimplePage[httppagination.MemberResponse]{}, nil
})
