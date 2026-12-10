package datatable

import (
	"github.com/alexchangmy/anvil/i18n"
	"github.com/alexchangmy/anvil/temporal"
	"github.com/alexchangmy/anvil/value"
)

// ExportRequest asks for every matching row as CSV or XLSX; paging is ignored.
//
// Example: datatable.ExportRequest{Format: datatable.CSV, Request: request}
//
//anvil:dto
type ExportRequest struct {
	Format  ExportFormat `json:"format"`
	Request Request      `json:"request"`
}

// DownloadQuery opens a ticket export with its bounded JSON request.
//
// Example: datatable.DownloadQuery{Format: datatable.CSV, Request: "{}"}
//
//anvil:query
type DownloadQuery struct {
	Format  ExportFormat `query:"format"`
	Request string       `query:"request"`
	// Locale preserves the issuing request's language. Omitted values use the
	// download request's negotiated locale.
	Locale value.Optional[i18n.LocaleID] `query:"locale"`
}

// ExportTicket is the download URL and expiry returned by ticket issuance.
//
// Example: datatable.ExportTicket{URL: location, ExpiresAt: expiresAt}
//
//anvil:dto
type ExportTicket struct {
	URL       string            `json:"url"`
	ExpiresAt temporal.DateTime `json:"expires_at"`
}
