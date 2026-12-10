package invalid

import (
	"anvil.test/goway/integrations"
	"github.com/alexchangmy/anvil/auth"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/pagination"
)

type OtherActor struct{ ID int64 }

var binding anvilhttp.GuardBinding[integrations.Actor]

var _ = pagination.Authenticated(integrations.List, binding, anvilhttp.AllOf(anvilhttp.Permissions(auth.Permission[OtherActor]{})))
