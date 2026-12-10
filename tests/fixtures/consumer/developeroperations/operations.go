package developeroperations

import (
	"context"

	"github.com/alexchangmy/anvil/application"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/logging"
)

// doc-example:begin inspect-log-files
func Inspect(ctx context.Context, services application.Services, channel logging.ChannelName) ([]logging.FileInfo, error) {
	owner, err := services.LogFiles.FileSink(channel)
	if err != nil {
		return nil, err
	}
	return owner.Files(ctx)
}

// doc-example:end inspect-log-files

func Observer() (anvilhttp.RequestObserver, error) { return anvilhttp.NewRequestMetrics(512) }
