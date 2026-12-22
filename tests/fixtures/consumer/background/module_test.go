package background_test

import "github.com/alexchangmy/anvil"

import (
	"context"
	"errors"
	"testing"
	"time"

	"anvil.test/consumer/background"
	"anvil.test/consumer/models"

	"github.com/alexchangmy/anvil/foundation"
	"github.com/alexchangmy/anvil/jobs"
	"github.com/alexchangmy/anvil/jobs/memory"
	"github.com/alexchangmy/anvil/keyspace"
	"github.com/alexchangmy/anvil/model"
)

type welcomeSender struct{ calls chan model.ID[models.User] }

func (s welcomeSender) SendWelcome(_ context.Context, id model.ID[models.User]) error {
	s.calls <- id
	return nil
}
func TestWorkerKernelRunsConsumerHandlerWithTypedService(t *testing.T) {
	backend, err := memory.New(memory.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	defer backend.Close()
	sender := welcomeSender{calls: make(chan model.ID[models.User], 1)}
	app, err := anvil.New().Register(background.Modules(sender, backend, keyspace.Namespace{Application: "consumer", Environment: "test"})...).Build(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	dispatcher, err := foundation.Resolve(app.Services(), background.DispatcherKey)
	if err != nil {
		t.Fatal(err)
	}
	id, err := model.NewIDAt[models.User](time.Now())
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := background.WelcomeJob.Dispatch(t.Context(), dispatcher, background.Welcome{UserID: id}, jobs.Options[background.Welcome]{})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- app.Run(ctx, foundation.Worker) }()
	select {
	case got := <-sender.calls:
		if got != id {
			t.Fatal("user ID changed")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("worker kernel did not execute")
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		found, err := background.WelcomeJob.Inspect(t.Context(), dispatcher, receipt.ID, "")
		if err != nil {
			t.Fatal(err)
		}
		if record, ok := found.Get(); ok && record.State == jobs.Succeeded {
			cancel()
			select {
			case err := <-done:
				if err != nil && !errors.Is(err, context.Canceled) {
					t.Fatal(err)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("worker kernel did not drain")
			}
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("worker did not acknowledge")
}
