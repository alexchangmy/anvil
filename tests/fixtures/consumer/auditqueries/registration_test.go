package auditqueries_test

import "github.com/alexchangmy/anvil"

import (
	"context"
	"errors"
	"testing"

	"anvil.test/consumer/auditqueries"

	"github.com/alexchangmy/anvil/audit"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/fault"
	"github.com/alexchangmy/anvil/foundation"
)

func TestAuditRegistrationRejectsDuplicateModelBeforeBoot(t *testing.T) {
	booted := false
	module := foundation.Module{Name: "duplicate.audit", OnRegister: func(r *foundation.Registrar) error {
		return audit.Register(r, auditqueries.Pool, auditqueries.History, audit.DefaultConfig(),
			orm.Auditing(auditqueries.Labels.Table, auditqueries.LabelPolicy),
			orm.Auditing(auditqueries.Labels.Table, auditqueries.LabelPolicy))
	}, OnBoot: func(context.Context, *foundation.Runtime) error { booted = true; return nil }}
	_, err := anvil.New().Register(module).Build(t.Context())
	if !errors.Is(err, fault.Duplicate) || booted {
		t.Fatal("duplicate model audit reached resource startup", err)
	}
}
