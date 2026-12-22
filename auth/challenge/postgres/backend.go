// Package postgres persists single-use recovery credentials through explicit
// migrations and generated queries. It borrows the application's existing pool.
package postgres

import (
	"context"
	"time"

	"github.com/alexchangmy/anvil/auth/challenge"
	"github.com/alexchangmy/anvil/clock"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/fault"
	"github.com/alexchangmy/anvil/internal/challengestore"
	"github.com/alexchangmy/anvil/internal/credential"
	"github.com/alexchangmy/anvil/internal/safeerror"
	"github.com/alexchangmy/anvil/internal/sqlname"
	"github.com/alexchangmy/anvil/internal/sqlscope"
	"github.com/alexchangmy/anvil/temporal"
)

// Config's schema is shared by challenge and domain-model queries inside the
// callback. Instances must share synchronized clocks. Construction does no I/O.
type Config struct {
	// Schema is the PostgreSQL schema of the challenge tables (DefaultConfig uses "public"). The adapter's
	// transactions set search_path to it and pg_temp only, so model callbacks must find their tables there
	// or qualify them. It must be a valid SQL name.
	Schema string
	// Clock supplies the current time for challenge expiry (DefaultConfig uses the system clock). It must not be nil.
	Clock clock.Clock
}

// DefaultConfig returns the public schema and system clock.
func DefaultConfig() Config { return Config{Schema: "public", Clock: clock.System{}} }

// Validate requires a valid SQL schema and a non-nil clock.
func (c Config) Validate() error {
	if !sqlname.Valid(c.Schema) || credential.IsNil(c.Clock) {
		return safeerror.NewFault(fault.Invalid, "challenge PostgreSQL adapter requires a schema and clock")
	}
	return nil
}

// Backend persists single-use challenges in PostgreSQL using a borrowed database pool.
type Backend struct {
	db     *database.DB
	config Config
}

// New validates configuration and creates an adapter borrowing db.
func New(db *database.DB, config Config) (*Backend, error) {
	if db == nil {
		return nil, safeerror.NewFault(fault.Invalid, "challenge PostgreSQL adapter requires a database pool")
	}
	if err := config.Validate(); err != nil {
		return nil, err
	}
	return &Backend{db: db, config: config}, nil
}

var _ challenge.Backend = (*Backend)(nil)

func (b *Backend) within(ctx context.Context, fn func(*database.Tx) error) error {
	if b == nil || b.db == nil || ctx == nil {
		return safeerror.NewFault(fault.Invalid, "challenge operation requires a backend and context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return b.db.Transaction(ctx, func(tx *database.Tx) error {
		// Validated schema control is infrastructure SQL. All row operations use the
		// shared generated query AST, including application callbacks.
		if err := sqlscope.SetLocal(ctx, tx, b.config.Schema); err != nil {
			return err
		}
		return fn(tx)
	}, database.TxOptions{Isolation: database.ReadCommitted})
}
func (b *Backend) now() (temporal.DateTime, error) {
	instant, err := temporal.NewDateTime(b.config.Clock.Now().UTC().Truncate(time.Microsecond))
	if err != nil {
		return temporal.DateTime{}, err
	}
	if instant.IsZero() {
		return temporal.DateTime{}, safeerror.NewFault(fault.Invalid, "challenge clock returned zero time")
	}
	return instant, nil
}
func entries(scope, subject string) orm.Query[challengestore.Entry] {
	f := challengestore.Entries
	q := challengestore.Entries.Query().Where(orm.Eq(f.Scope, scope))
	if subject != "" {
		q = q.Where(orm.Eq(f.SubjectKey, subject))
	}
	return q
}
func validateCredential(address challenge.Address, hash challenge.Digest) error {
	if err := address.Validate(); err != nil {
		return err
	}
	if hash.IsZero() {
		return safeerror.NewFault(fault.Invalid, "challenge credential hash is empty")
	}
	return nil
}
