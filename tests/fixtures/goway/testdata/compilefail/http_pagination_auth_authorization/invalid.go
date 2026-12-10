package invalid

import (
	"context"

	"anvil.test/goway/integrations"
	"github.com/alexchangmy/anvil/database/orm"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/pagination"
)

type OtherActor struct{ ID int64 }

var _ = pagination.AuthorizeActor[anvilhttp.NoPath, integrations.Filters, orm.PageRequest, integrations.Actor, orm.PageResult[integrations.Response], pagination.NumberedResponse[integrations.Response]](pagination.Authenticated(integrations.List, anvilhttp.GuardBinding[integrations.Actor]{}), func(context.Context, OtherActor, integrations.Request) error { return nil })
