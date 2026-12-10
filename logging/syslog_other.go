//go:build windows || plan9

package logging

import (
	"log/slog"

	"github.com/alexchangmy/anvil/fault"
	"github.com/alexchangmy/anvil/internal/safeerror"
)

const syslogSupported = false

type syslogConnection struct{}

func openSyslog(SyslogConfig) (*syslogConnection, error) {
	return nil, safeerror.NewFault(fault.Invalid, "syslog logging is unsupported on this platform")
}
func (*syslogConnection) writeRecord([]byte, slog.Level) (int, error) {
	return 0, safeerror.NewFault(fault.Invalid, "syslog logging is unsupported on this platform")
}

// Close releases no resources on platforms without syslog support.
func (*syslogConnection) Close() error { return nil }
