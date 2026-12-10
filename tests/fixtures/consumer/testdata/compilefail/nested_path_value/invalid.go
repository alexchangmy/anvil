package invalid

import (
	n "anvil.test/consumer/nestedbindings"

	"github.com/alexchangmy/anvil/http/modelbinding"
)

var _ = modelbinding.ByColumn[n.Path, n.Project, n.Slug](nil, n.ProjectRecords.Query(), n.ProjectRecords.Slug, func(n.Path) int64 { return 1 })
