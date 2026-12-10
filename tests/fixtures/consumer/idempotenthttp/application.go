package idempotenthttp

import (
	"context"
	"math"
	"strings"
	"sync/atomic"

	"anvil.test/consumer/internal/authfixture"
	"github.com/alexchangmy/anvil/application"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/migrate"
	"github.com/alexchangmy/anvil/events"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/modelbinding"
	"github.com/alexchangmy/anvil/infrastructure"
	"github.com/alexchangmy/anvil/outbox/publisher"
	"github.com/alexchangmy/anvil/validation"
)

var Rejected = anvilhttp.DefineError("order_rejected", 422, "The order was rejected.")

type Request = anvilhttp.Input[Path, anvilhttp.NoQuery, Submission]

// doc-example:begin order-route-types
var Created = events.Define[Receipt]("idempotent.order", 1)

type BoundRequest = modelbinding.Input[Path, anvilhttp.NoQuery, Submission, Workspace]

// doc-example:end order-route-types

type Hooks struct {
	Deny          *atomic.Bool
	Calls         *atomic.Int32
	InTransaction func(context.Context, *database.Tx, BoundRequest) error
	AfterCommit   func(context.Context, Receipt) error
}

func Defaults() application.Settings {
	settings := application.DefaultSettings()
	settings.HTTP.Server.Address = "127.0.0.1:0"
	settings.Features.Events.Enabled = true
	settings.Features.Outbox.Enabled = true
	settings.Features.Idempotency.Enabled = true
	settings.Services.Database.Connections = infrastructure.DatabaseConnections{"default": infrastructure.DefaultConnectionSettings()}
	return settings
}
func Migrations() []migrate.Definition {
	return []migrate.Definition{{Key: migrate.Key{Origin: "consumer.idempotent", ID: "001_orders"}, Version: "v1", SQL: []string{
		`CREATE TABLE idem_workspaces(id bigint PRIMARY KEY,tenant text NOT NULL,enabled boolean NOT NULL)`,
		`CREATE TABLE idem_orders(id uuid PRIMARY KEY,workspace_id bigint NOT NULL REFERENCES idem_workspaces(id),caller bigint NOT NULL,name text NOT NULL)`,
		`CREATE TABLE idem_deliveries(id uuid PRIMARY KEY,payload jsonb NOT NULL)`,
		`INSERT INTO idem_workspaces(id,tenant,enabled) VALUES(1,'tenant-a',true),(2,'tenant-b',true)`,
	}}}
}
func Endpoint() anvilhttp.Endpoint[Path, anvilhttp.NoQuery, Submission, Receipt] {
	ordersCreateRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "orders.create", Method: anvilhttp.POST, Access: anvilhttp.Guarded}, PathDescriptor())
	ordersCreateEndpoint := anvilhttp.DefineEndpoint(ordersCreateRoute, anvilhttp.EmptyQuery(), SubmissionBody(), ReceiptResponse(201))
	ordersCreateEndpoint = anvilhttp.ConfigureEndpoint(ordersCreateEndpoint, anvilhttp.Errors(Rejected, OrderExists))
	ordersCreateEndpoint = anvilhttp.PrepareEndpoint(ordersCreateEndpoint, func(_ context.Context, in Request) (anvilhttp.NoQuery, Submission, error) {
		in.Body.Name = strings.TrimSpace(in.Body.Name)
		return in.Query, in.Body, nil
	})

	return anvilhttp.ValidateBody(ordersCreateEndpoint, validation.Rules(validation.DefineField("name", func(in Submission) string { return in.Name }), validation.NonBlank[string]()))
}

// Build uses ordinary configured infrastructure. Only the idempotent callback's
// supplied transaction owns business writes and existing outbox enqueue.
func Build(ctx context.Context, settings application.Settings, hooks Hooks, options ...application.Option) (*application.App, error) {
	return application.New(settings, options...).Events(application.Topic(Created)).Features(func(services application.Services) (application.FeatureDeclarations, error) {
		db, err := services.Database()
		if err != nil {
			return application.FeatureDeclarations{}, err
		}
		return application.FeatureDeclarations{Outbox: []publisher.Route{{Kind: "event", Destination: "orders", Publish: func(ctx context.Context, message publisher.Message) error {
			payload, err := message.PayloadJSON()
			if err != nil {
				return err
			}
			_, err = db.Exec(ctx, `INSERT INTO idem_deliveries(id,payload) VALUES($1,$2::jsonb) ON CONFLICT(id) DO NOTHING`, message.ID(), payload)
			return err
		}}}}, nil
	}).HTTP(func(services application.Services) ([]anvilhttp.RouteRegistration, error) {
		db, err := services.Database()
		if err != nil {
			return nil, err
		}
		store, err := services.Idempotency()
		if err != nil {
			return nil, err
		}
		bus, err := services.Events()
		if err != nil {
			return nil, err
		}
		producer, err := events.PrepareOutbox("orders", bus)
		if err != nil {
			return nil, err
		}
		transport, guard, err := Authentication()
		if err != nil {
			return nil, err
		}
		binding, err := anvilhttp.BindGuard(transport, guard)
		if err != nil {
			return nil, err
		}

		scopes, err := auth.NewAccessScopes(authfixture.OrdersCreate)
		if err != nil {
			return nil, err
		}
		ordersCreateEndpoint := Endpoint()
		required := anvilhttp.Authenticated(ordersCreateEndpoint, binding, anvilhttp.AllOf(anvilhttp.Scopes(scopes)))

		required = anvilhttp.AuthorizeActor(required, func(_ context.Context, _ Actor, in Request) error {
			if in.Body.Name == "request-denied" || hooks.Deny != nil && hooks.Deny.Load() {
				return anvilhttp.Forbidden
			}
			return nil
		})

		return []anvilhttp.RouteRegistration{OrderRoute(db, required, guard, store, func(ctx context.Context, tx *database.Tx, actor Actor, in BoundRequest) (Receipt, error) {
			if hooks.Calls != nil {
				hooks.Calls.Add(1)
			}
			receipt, err := CreateOrder(ctx, tx, actor, in, producer)
			if err != nil {
				return Receipt{}, err
			}
			if hooks.InTransaction != nil {
				if err := hooks.InTransaction(ctx, tx, in); err != nil {
					return Receipt{}, err
				}
			}
			if hooks.AfterCommit != nil {
				if err := tx.AfterCommit(func(ctx context.Context) error { return hooks.AfterCommit(ctx, receipt) }); err != nil {
					return Receipt{}, err
				}
			}
			switch in.Request.Body.Failure {
			case "business":
				return Receipt{}, Rejected
			case "encode":
				receipt.Score = math.NaN()
			case "oversized":
				receipt.Name = strings.Repeat("x", settings.Features.Idempotency.Config.MaxResultBytes)
			}
			return receipt, nil
		})}, nil
	}).Build(ctx)
}
