package invalid

import (
	"anvil.test/goway/integrations"
	"context"
	"github.com/alexchangmy/anvil/database/orm"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/pagination"
)

type OtherActor struct{ ID int64 }

var other anvilhttp.GuardBinding[OtherActor]

var _ = pagination.HandleAuthenticated(pagination.Authenticated(integrations.List, other, other.AnyActor()), func(context.Context, integrations.Actor, integrations.Request) (orm.PageResult[integrations.Response], error) {
	return orm.PageResult[integrations.Response]{}, nil
})
