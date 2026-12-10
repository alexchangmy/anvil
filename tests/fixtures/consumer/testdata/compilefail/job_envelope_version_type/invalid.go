package compilefail

import "github.com/alexchangmy/anvil/jobs"

var _ jobs.EnvelopeVersion = jobs.Version(2)
