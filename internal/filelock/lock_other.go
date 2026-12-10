//go:build !darwin && !linux

package filelock

import (
	"os"

	"github.com/alexchangmy/anvil/fault"
	"github.com/alexchangmy/anvil/internal/safeerror"
)

func Try(*os.File) (bool, error) { return try(nil, exclusive) }
func try(*os.File, mode) (bool, error) {
	return false, safeerror.NewFault(fault.Invalid, "filesystem locks require macOS or Linux")
}
