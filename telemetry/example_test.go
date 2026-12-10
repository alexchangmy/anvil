package telemetry_test

import (
	"fmt"
	"time"

	"github.com/alexchangmy/anvil/clock"
	"github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/observability"
	"github.com/alexchangmy/anvil/telemetry"
)

func ExampleNewCollector() {
	collector, err := telemetry.NewCollector(telemetry.CollectorConfig{
		Instance: "worker-1", Release: "release-1",
		MaxSeries: 1024, MaxEvents: 1024, MaxPendingBatches: 6,
		PendingRetention: time.Hour,
	}, clock.System{})
	if err != nil {
		panic(err)
	}
	// Register these with the existing HTTP server and recorder during assembly.
	var observer http.SecurityRequestObserver = collector
	var reporter observability.Reporter = collector.Report
	fmt.Println(observer != nil, reporter != nil, !collector.RunID().IsZero())
	// Output: true true true
}
