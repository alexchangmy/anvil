package application

import (
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/foundation"
	"github.com/alexchangmy/anvil/idempotency"
	"github.com/alexchangmy/anvil/infrastructure"
	"github.com/alexchangmy/anvil/keyspace"
)

// IdempotencySettings configures the idempotency store and its database connection.
type IdempotencySettings struct {
	Enabled  bool
	Database database.ConnectionName
	Config   idempotency.Config
}

// DefaultIdempotencySettings returns default idempotency store settings.
func DefaultIdempotencySettings() IdempotencySettings {
	return IdempotencySettings{Config: idempotency.DefaultConfig()}
}

const IdempotencyProvider foundation.ProviderID = "anvil.application.idempotency"

var IdempotencyKey = foundation.NewKey[*idempotency.Store](string(IdempotencyProvider))

func registerIdempotency(builder *foundation.Builder, settings IdempotencySettings, namespace keyspace.Namespace) {
	if !settings.Enabled {
		return
	}
	builder.Register(idempotency.Module(IdempotencyProvider, IdempotencyKey, []foundation.ProviderID{infrastructure.DatabaseProvider(settings.Database)}, func(r foundation.Resolver) (*idempotency.Store, error) {
		db, err := foundation.Resolve(r, infrastructure.DatabaseKey(settings.Database))
		if err != nil {
			return nil, err
		}
		return idempotency.New(db, namespace, settings.Config)
	}))
}

// Idempotency resolves the application's idempotency store.
func (s Services) Idempotency() (*idempotency.Store, error) { return Resolve(s, IdempotencyKey) }
