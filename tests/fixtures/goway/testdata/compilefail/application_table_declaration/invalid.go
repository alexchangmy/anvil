package invalid

import "github.com/alexchangmy/anvil/application"

var _ = application.WithTables(struct{}{})
