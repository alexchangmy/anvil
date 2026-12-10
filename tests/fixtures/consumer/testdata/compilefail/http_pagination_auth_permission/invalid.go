package invalid

import (
	"anvil.test/consumer/httppagination"
	"github.com/alexchangmy/anvil/auth"
	anvilhttp "github.com/alexchangmy/anvil/http"
	pagination "github.com/alexchangmy/anvil/http/pagination"
)

type OtherActor struct{ ID int64 }

var binding anvilhttp.GuardBinding[httppagination.Actor]

var _ = pagination.Authenticated(httppagination.GuardedList, binding, anvilhttp.AllOf(anvilhttp.Permissions(auth.Permission[OtherActor]{})))
