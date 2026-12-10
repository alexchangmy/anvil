package invalid

import (
	"anvil.test/consumer/httppagination"
	"anvil.test/consumer/models"
	"context"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/pagination"
)

var _ = pagination.Handle(httppagination.CursorList, func(context.Context, pagination.CursorRequest[anvilhttp.NoPath, httppagination.MemberFilters, models.User]) (httppagination.CursorListResult, error) {
	return httppagination.CursorListResult{}, nil
})
