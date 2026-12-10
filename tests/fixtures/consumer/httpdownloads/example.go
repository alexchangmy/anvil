package httpdownloads

import (
	"context"
	"os"

	anvilhttp "github.com/alexchangmy/anvil/http"
)

// ReportRoute is the complete minimal example used by the download guide. The
// application owns root; the framework opens and closes each response file.
// doc-example:begin local-download
func ReportRoute(root *os.Root) (*anvilhttp.Router, error) {
	reportsDownloadRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "reports.download", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/report"))
	endpoint := anvilhttp.DefineEndpoint(
		reportsDownloadRoute,
		anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.DownloadResponse("application/pdf"),
	)

	return anvilhttp.NewRouter(endpoint.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (anvilhttp.Download, error) {
		return anvilhttp.LocalDownload(root, "reports/monthly.pdf").WithName("report.pdf").WithMediaType("application/pdf"), nil
	}))
}

// doc-example:end local-download
