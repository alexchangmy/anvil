package invalid

import (
	"anvil.test/consumer/httppagination"
	"context"
	"github.com/alexchangmy/anvil/database/orm"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/pagination"
)

type OtherActor struct{ ID int64 }

var other anvilhttp.GuardBinding[OtherActor]

var _ = pagination.HandleAuthenticated(pagination.Authenticated(httppagination.GuardedSimpleList, other, other.AnyActor()), func(context.Context, httppagination.Actor, httppagination.ListRequest) (orm.SimplePage[httppagination.MemberResponse], error) {
	return orm.SimplePage[httppagination.MemberResponse]{}, nil
})
