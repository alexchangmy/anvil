package postgres

import "github.com/alexchangmy/anvil/database/migrate"

// MigrationOrigin is the origin under which the migration runner records the cache table migrations.
const MigrationOrigin migrate.Origin = "anvil.cache"

// CreateCache identifies the migration that creates anvil_cache_entries and its expiry index.
const CreateCache migrate.ID = "000001_create_cache"

// Migrations are applied explicitly by the ordinary runner in Config.Schema.
// Table rows are isolated by their complete application/environment addresses.
func Migrations() []migrate.Definition {
	return []migrate.Definition{{Key: migrate.Key{Origin: MigrationOrigin, ID: CreateCache}, Version: "v0.1.0", SQL: []string{
		`CREATE TABLE anvil_cache_entries (
 key text PRIMARY KEY CHECK(key ~ '^[0-9a-f]{64}$'),
 address text NOT NULL CHECK(octet_length(address) BETWEEN 1 AND 16384),
 payload bytea NOT NULL CHECK(octet_length(payload) <= 67108864),
 expires_at timestamptz CHECK(expires_at IS NULL OR isfinite(expires_at))
 )`,
		`CREATE INDEX anvil_cache_expiry ON anvil_cache_entries (expires_at,key) WHERE expires_at IS NOT NULL`,
	}}}
}
