package invalid

import (
	"anvil.test/consumer/httppagination"
	"anvil.test/consumer/models"
	"context"
	"github.com/alexchangmy/anvil/http/pagination"
)

var _ = pagination.Handle(httppagination.CursorList, func(context.Context, httppagination.CursorListRequest) (pagination.CursorResult[models.User, httppagination.MemberResponse], error) {
	return pagination.CursorResult[models.User, httppagination.MemberResponse]{}, nil
})
