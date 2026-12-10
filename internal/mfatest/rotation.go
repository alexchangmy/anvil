// Package mfatest supplies factor bindings for tests that never load models.
package mfatest

import (
	"context"
	"testing"

	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/auth/lockout"
	"github.com/alexchangmy/anvil/auth/lockout/memory"
	"github.com/alexchangmy/anvil/auth/mfa"
	"github.com/alexchangmy/anvil/clock"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/codec"
	"github.com/alexchangmy/anvil/keyspace"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

type subject struct{}

func (subject) AnvilIdentity() (model.Identity, error) { panic("rotation loaded a model") }

// RotationBinding constructs a typed binding whose model callbacks fail if used.
func RotationBinding(t testing.TB, store *mfa.Store, address mfa.Address) mfa.RotationBinding {
	t.Helper()
	backend, err := memory.New(1, clock.System{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = backend.Close() })
	locks, err := lockout.NewStore(backend, lockout.DefaultConfig(address.Namespace))
	if err != nil {
		t.Fatal(err)
	}
	attempts, err := lockout.Define("mfa.rotation", keyspace.SignedKeys[int64](), lockout.DefaultPolicy()).Bind(locks)
	if err != nil {
		t.Fatal(err)
	}
	provider := auth.DefineProvider(address.Provider, model.NewReference[subject](address.Model, int64(1), codec.Signed[int64]()), func(context.Context, int64) (value.Optional[subject], error) {
		panic("rotation looked up a model")
	}, func(context.Context, subject) (bool, error) { panic("rotation checked model eligibility") })
	factors, err := mfa.New(store, provider, mfa.Model[subject, int64]{
		Lock: func(context.Context, *database.Tx, int64) (value.Optional[subject], error) {
			panic("rotation locked a model")
		},
		Enabled: func(subject) bool { panic("rotation read model state") },
		SetEnabled: func(context.Context, *database.Tx, subject, bool) (subject, error) {
			panic("rotation changed model state")
		},
		AccountLabel: func(subject) (string, error) { panic("rotation read an account label") },
		CanDisable:   func(context.Context, subject) (bool, error) { panic("rotation checked model policy") },
		Invalidate:   func(context.Context, *database.Tx, subject) error { panic("rotation revoked credentials") },
	}, attempts)
	if err != nil {
		t.Fatal(err)
	}
	return factors
}
