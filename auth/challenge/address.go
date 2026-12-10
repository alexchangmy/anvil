package challenge

import (
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/fault"
	"github.com/alexchangmy/anvil/internal/credential"
	"github.com/alexchangmy/anvil/internal/safeerror"
	"github.com/alexchangmy/anvil/keyspace"
	"github.com/alexchangmy/anvil/model"
)

// Address is an infrastructure boundary. Models retain their concrete key type
// in public flows; only persistence serializes identity.
type Address struct {
	Namespace keyspace.Namespace
	Provider  auth.ProviderName
	Model     string
	Purpose   Kind
}

// Validate checks the recovery purpose, namespace, provider and model.
func (a Address) Validate() error {
	if a.Purpose != ResetPassword && a.Purpose != VerifyEmail {
		return safeerror.NewFault(fault.Invalid, "invalid challenge purpose")
	}
	return credential.ValidateAddress(a.Namespace, string(a.Purpose), string(a.Provider), a.Model)
}

// Key validates the address and returns its opaque persistence scope.
func (a Address) Key() (string, error) {
	if err := a.Validate(); err != nil {
		return "", err
	}
	return credential.AddressKey(a.Namespace, string(a.Purpose), string(a.Provider), a.Model)
}

// SubjectKey returns the subject's opaque key within the validated challenge address.
func (a Address) SubjectKey(identity model.Identity) (string, error) {
	scope, err := a.Key()
	if err != nil {
		return "", err
	}
	return credential.SubjectKey(scope, a.Model, identity)
}
