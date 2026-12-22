package credential

import (
	"crypto/sha256"
	"encoding/json"

	"github.com/alexchangmy/anvil/fault"
	"github.com/alexchangmy/anvil/internal/identifier"
	"github.com/alexchangmy/anvil/internal/safeerror"
	"github.com/alexchangmy/anvil/internal/sqlname"
	"github.com/alexchangmy/anvil/keyspace"
	"github.com/alexchangmy/anvil/model"
)

func ValidateAddress(namespace keyspace.Namespace, guard, provider, table string) error {
	if err := namespace.Validate(); err != nil {
		return err
	}
	if !identifier.Semantic(guard) || !identifier.Semantic(provider) || !sqlname.Table(table) {
		return safeerror.NewFault(fault.Invalid, "invalid credential address")
	}
	return nil
}
func AddressKey(namespace keyspace.Namespace, guard, provider, table string) (string, error) {
	if err := ValidateAddress(namespace, guard, provider, table); err != nil {
		return "", err
	}
	return key([]string{namespace.Application, namespace.Environment, guard, provider, table}), nil
}
func SubjectKey(scope, table string, identity model.Identity) (string, error) {
	if err := identity.Validate(); err != nil {
		return "", err
	}
	if identity.ModelName() != table {
		return "", safeerror.NewFault(fault.Invalid, "credential identity belongs to a different model")
	}
	encoded, err := identity.KeyJSON()
	if err != nil {
		return "", err
	}
	return key([]string{scope, encoded}), nil
}
func key(parts []string) string {
	// JSON quotes and escapes each component: separators inside values cannot collide.
	return Fingerprint(parts...).Hex()
}

// Fingerprint hashes exact ordered UTF-8 components using the same unambiguous
// encoding as credential addresses. Callers validate their own size/shape limits.
func Fingerprint(parts ...string) Digest {
	encoded, _ := json.Marshal(parts)
	return Digest{bytes: sha256.Sum256(encoded)}
}
