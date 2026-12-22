package auth

import (
	"github.com/alexchangmy/anvil/fault"
	"github.com/alexchangmy/anvil/internal/safeerror"
)

// LimitPolicy selects what a credential store does when issuing would exceed a
// subject's active-credential cap. Pending-MFA credentials use their own small
// cap, and at that cap a new one replaces the oldest pending credential under
// either policy. Impersonation sessions are counted separately under that same
// cap and replace the oldest of their own when it is full.
type LimitPolicy string

const (
	// RejectNew keeps existing credentials and fails issuance with CredentialLimit.
	RejectNew LimitPolicy = "reject_new"
	// EvictOldest revokes the subject's oldest active credentials of the same
	// kind so the new one fits. It never revokes pending-MFA credentials.
	EvictOldest LimitPolicy = "evict_oldest"
)

// Validate accepts only RejectNew and EvictOldest.
func (p LimitPolicy) Validate() error {
	if p != RejectNew && p != EvictOldest {
		return safeerror.NewFault(fault.Invalid, "invalid credential limit policy")
	}
	return nil
}
