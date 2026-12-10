package tooling

import (
	"context"

	"anvil.test/consumer/models"

	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/postgres"
	"github.com/alexchangmy/anvil/foundation"
	"github.com/alexchangmy/anvil/value"
)

func routedDatabase(primaryConfig, readConfig postgres.Config, DatabaseProvider foundation.ProviderID, DatabaseKey foundation.Key[*database.DB]) foundation.Module {
	// doc-example:begin database-routing-1
	routing := postgres.RoutingConfig{
		Primary:        primaryConfig,
		Read:           value.Set(readConfig),
		MaxConnections: 24,
	}
	module := postgres.RoutedModule(DatabaseProvider, DatabaseKey, routing)
	// Register module through the ordinary application builder.
	// doc-example:end database-routing-1
	return module
}

func routedReads(ctx context.Context, db *database.DB) error {
	// doc-example:begin database-routing-2
	recent, err := orm.All(ctx, db, models.Users.Query().Limit(10))
	if err != nil {
		return err
	}
	consistent, err := orm.All(ctx, db.Primary(), models.Users.Query().Limit(10))
	if err != nil {
		return err
	}
	// doc-example:end database-routing-2
	_ = recent
	_ = consistent
	return err
}
