package idempotenthttp

import (
	"context"
	"strconv"

	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/events"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/modelbinding"
	"github.com/alexchangmy/anvil/idempotency"
	"github.com/alexchangmy/anvil/value"
)

// doc-example:begin authenticated-idempotency
func OrderRoute(db database.Executor, endpoint anvilhttp.AuthenticatedEndpoint[Path, anvilhttp.NoQuery, Submission, Actor, Receipt], guard auth.Guard[Actor], store *idempotency.Store, create func(context.Context, *database.Tx, Actor, BoundRequest) (Receipt, error)) anvilhttp.RouteRegistration {
	resolver := modelbinding.Define(func(ctx context.Context, path Path) (value.Optional[Workspace], error) {
		actor, err := guard.Require(ctx)
		if err != nil {
			return value.Optional[Workspace]{}, err
		}
		workspaces := Workspaces.Query().Where(orm.Eq(Workspaces.Tenant, actor.Tenant))
		return orm.Keyed(workspaces, Workspaces.Key()).Find(ctx, db, path.Workspace)
	})

	endpointReplay := anvilhttp.IdempotentAuthenticated(endpoint, store, idempotency.Definition{ID: "orders.create", Version: 1})
	operation := modelbinding.BindAuthenticatedIdempotent(endpointReplay, resolver)
	operation = modelbinding.AuthorizeAuthenticatedIdempotentResource(
		operation,
		func(_ context.Context, _ Actor, in BoundRequest) error {
			if !in.Model.Enabled {
				return anvilhttp.Forbidden
			}
			return nil
		},
	)

	operation = modelbinding.AuthenticatedIdempotentHeaders(operation, func(_ context.Context, result Receipt) ([]anvilhttp.ResponseHeader, error) {
		return []anvilhttp.ResponseHeader{{Name: "Location", Value: anvilhttp.HeaderValue("/orders/" + result.ID.String())}}, nil
	})
	return operation.Handle(func(_ context.Context, actor Actor, _ BoundRequest) (idempotency.Scope, error) {
		return idempotency.NewScope(actor.Tenant, strconv.FormatInt(actor.ID, 10))
	}, create)
}

// doc-example:end authenticated-idempotency

// doc-example:begin create-order-transaction
func CreateOrder(ctx context.Context, tx *database.Tx, actor Actor, in BoundRequest, producer *events.Outbox) (Receipt, error) {
	order, err := orm.Insert(ctx, tx, Orders.Table,
		orm.Set(Orders.WorkspaceID, in.Model.ID),
		orm.Set(Orders.Caller, actor.ID),
		orm.Set(Orders.Name, in.Request.Body.Name),
	)
	if err != nil {
		return Receipt{}, err
	}
	receipt := Receipt{ID: order.ID, Name: order.Name, Memo: in.Request.Body.Memo, Score: 1}
	if _, err := Created.Enqueue(ctx, tx, producer, receipt); err != nil {
		return Receipt{}, err
	}
	return receipt, nil
}

// doc-example:end create-order-transaction
