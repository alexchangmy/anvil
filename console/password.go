package console

import (
	"context"
	"io"
	"strings"

	"github.com/alexchangmy/anvil/auth/password"
	"github.com/alexchangmy/anvil/fault"
	"github.com/alexchangmy/anvil/internal/safeerror"
	"github.com/alexchangmy/anvil/secret"
)

// ReadPassword reads one bounded password line from a command's input, so a
// password is never a command argument. One trailing line ending is removed.
//
// Example: plain, err := console.ReadPassword(ctx, streams.In)
func ReadPassword(ctx context.Context, in io.Reader) (password.Plaintext, error) {
	if ctx == nil || in == nil {
		return password.Plaintext{}, safeerror.NewFault(fault.Invalid, "reading a password requires a context and input")
	}
	raw, err := io.ReadAll(io.LimitReader(in, password.MaxPasswordBytes+3))
	if ctx.Err() != nil {
		return password.Plaintext{}, ctx.Err()
	}
	if err != nil {
		return password.Plaintext{}, safeerror.NewFault(fault.Invalid, "cannot read password from stdin")
	}
	input := string(raw)
	if strings.HasSuffix(input, "\r\n") {
		input = strings.TrimSuffix(input, "\r\n")
	} else {
		input = strings.TrimSuffix(input, "\n")
	}
	if len(input) > password.MaxPasswordBytes || strings.ContainsAny(input, "\r\n") {
		return password.Plaintext{}, safeerror.NewFault(fault.Invalid, "stdin must contain one bounded password")
	}
	return password.NewPlaintext(secret.New(input))
}
