package invalid

import (
	"anvil.test/consumer/httppagination"
	"context"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/pagination"
)

type OtherActor struct{ ID int64 }

var other anvilhttp.GuardBinding[OtherActor]

var _ = pagination.HandleAuthenticated(pagination.Authenticated(httppagination.GuardedCursorList, other, other.AnyActor()), func(context.Context, httppagination.Actor, httppagination.CursorListRequest) (httppagination.CursorListResult, error) {
	return httppagination.CursorListResult{}, nil
})
