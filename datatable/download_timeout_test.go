package datatable

import (
	anvilhttp "github.com/alexchangmy/anvil/http"
	"testing"
	"time"
)

func TestManagerDownloadTimeoutKeepsNilAndRouteBounds(t *testing.T) {
	var missing *Manager
	if missing.DownloadTimeout() != 0 {
		t.Fatal("nil manager timeout changed")
	}
	ordinary := &Manager{config: DefaultConfig()}
	if ordinary.DownloadTimeout() != 20*time.Minute {
		t.Fatal("default timeout changed")
	}
	maximum := &Manager{config: Config{ExportTimeout: anvilhttp.MaxRouteTimeout}}
	if maximum.DownloadTimeout() != anvilhttp.MaxRouteTimeout {
		t.Fatal("timeout exceeded route maximum")
	}
}
