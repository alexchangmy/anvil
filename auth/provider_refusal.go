package auth

import (
	"fmt"

	"github.com/alexchangmy/anvil/fault"
	"github.com/alexchangmy/anvil/internal/safeerror"
	"github.com/alexchangmy/anvil/internal/sqlowner"
	"github.com/alexchangmy/anvil/model"
)

// AnvilRefusedProvider is the framework adapters' bridge for a provider that
// cannot be built: Validate, and so every registration, reports message naming
// the provider. Applications use DefineProvider.
func AnvilRefusedProvider[M model.Identifiable, K any](name ProviderName, message string, seal sqlowner.MetadataSeal) Provider[M, K] {
	if !seal.Valid() {
		return Provider[M, K]{}
	}
	return Provider[M, K]{definition: &providerDefinition[M, K]{id: &declarationID{}, name: name, refusal: safeerror.NewFault(fault.Invalid, fmt.Sprintf("authentication provider %q: %s", string(name), message))}}
}

// AnvilRefusedPasswordModel is the framework adapters' bridge for a password
// model that cannot be built: Validate, and so NewPasswordLogin, reports reason
// even after the application replaces callbacks.
func AnvilRefusedPasswordModel[M model.Identifiable, I any](reason error, seal sqlowner.MetadataSeal) PasswordModel[M, I] {
	if !seal.Valid() {
		return PasswordModel[M, I]{}
	}
	return PasswordModel[M, I]{refusal: reason}
}
