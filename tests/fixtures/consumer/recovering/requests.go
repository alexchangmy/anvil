package recovering

import (
	"github.com/alexchangmy/anvil/auth/emailverification"
	"github.com/alexchangmy/anvil/auth/password"
	"github.com/alexchangmy/anvil/auth/passwordreset"
)

// doc-example:begin recovery-request-inputs

//anvil:dto http=body
type ResetRequest struct {
	Token    passwordreset.Token[Member] `json:"token"`
	Password password.Plaintext          `json:"password" client:"kind=password"`
}

//anvil:dto http=body
type VerificationRequest struct {
	Token emailverification.Token[Member] `json:"token"`
}

// doc-example:end recovery-request-inputs

//anvil:dto http=body
type LinkRequest struct {
	Email string `json:"email"`
}
