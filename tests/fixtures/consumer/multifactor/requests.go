package multifactor

import (
	"github.com/alexchangmy/anvil/auth/mfa"
	"github.com/alexchangmy/anvil/auth/password"
)

// PasswordCredentials is reverified for each factor-management operation.
// It is never accepted as an authenticated model or reusable reauth ticket.
type PasswordCredentials struct {
	Email    string             `json:"email"`
	Password password.Plaintext `json:"password" client:"kind=password"`
}

//anvil:dto http=body
type EnrollmentRequest struct {
	Credentials PasswordCredentials `json:"credentials"`
}

//anvil:dto http=body
type ConfirmationRequest struct {
	Credentials  PasswordCredentials       `json:"credentials"`
	EnrollmentID mfa.EnrollmentID[Account] `json:"enrollment_id"`
	Code         mfa.TOTPCode              `json:"code"`
}

//anvil:dto http=body
type RegenerationRequest struct {
	Credentials PasswordCredentials `json:"credentials"`
	Code        mfa.TOTPCode        `json:"code"`
}
