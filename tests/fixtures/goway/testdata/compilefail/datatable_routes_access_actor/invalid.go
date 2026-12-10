package compilefail

import (
	"github.com/alexchangmy/anvil/datatable"
	h "github.com/alexchangmy/anvil/http"
)

type actor struct{ ID int }
type authority struct{ Tenant int }

var _ datatable.ReadOption[actor] = datatable.ReadAccess[authority](h.AllOf(h.Permissions[authority]()))
