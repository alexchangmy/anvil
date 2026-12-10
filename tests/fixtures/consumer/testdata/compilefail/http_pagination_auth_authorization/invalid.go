package invalid

import (
	"context"

	"anvil.test/consumer/httppagination"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/database/orm"
	anvilhttp "github.com/alexchangmy/anvil/http"
	pagination "github.com/alexchangmy/anvil/http/pagination"
)

type OtherActor struct{ ID int64 }

var _ = pagination.AuthorizeActor[anvilhttp.NoPath, httppagination.MemberFilters, orm.PageRequest, httppagination.Actor, orm.PageResult[httppagination.MemberResponse], pagination.NumberedResponse[httppagination.MemberResponse]](httppagination.AuthenticatedNumbered(httppagination.GuardedList, anvilhttp.GuardBinding[httppagination.Actor]{}, auth.AccessScopes[httppagination.Actor]{}), func(context.Context, OtherActor, httppagination.ListRequest) error { return nil })
