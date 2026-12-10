// Package httpquery exercises typed query binding from an independent consumer.
package httpquery

import (
	"anvil.test/consumer/models"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

// doc-example:begin query-presence

//anvil:query
type SearchInput struct {
	User     model.ID[models.User]
	Search   value.Optional[string] `query:"q"`
	Statuses []models.Status        `query:"status"`
}

// doc-example:end query-presence

type OtherInput struct{ Search string }

var SearchParameters = SearchInputDescriptor()

func Parameters() anvilhttp.Query[SearchInput] { return SearchInputDescriptor() }
