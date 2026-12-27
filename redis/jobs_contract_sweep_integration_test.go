package redis

import (
	"context"
	"encoding/json"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/alexchangmy/anvil/internal/jobtest"
	"github.com/alexchangmy/anvil/jobs"
	"github.com/alexchangmy/anvil/lease"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
	driver "github.com/redis/go-redis/v9"
)

var allJobStates = [...]jobs.State{
	jobs.Blocked,
	jobs.Waiting,
	jobs.Reserved,
	jobs.Running,
	jobs.Succeeded,
	jobs.Failed,
	jobs.Cancelled,
}

const quarantineFullSweepInterval = 32

// quarantineSweepBackend checks the quarantine index after every Redis-touching
// operation (reads included) and periodically runs a full JobStats, all-states
// JobList, tracked JobWorkflowStatus, and JobQuarantined sweep. Healthy work
// must never be quarantined by any operation.
type quarantineSweepBackend struct {
	t             *testing.T
	client        *Client
	key           jobs.Key
	keys          []string
	backend       *JobBackend
	opMu          sync.Mutex
	calls         int
	lastRecords   map[string]string
	lastEnvelopes map[string]string
	workflows     map[jobs.WorkflowID]struct{}
}

var _ jobs.Backend = (*quarantineSweepBackend)(nil)
var _ jobs.WakeBackend = (*quarantineSweepBackend)(nil)
var _ jobs.StatsBackend = (*quarantineSweepBackend)(nil)
var _ jobs.WorkflowStatusBackend = (*quarantineSweepBackend)(nil)
var _ jobs.RetryBackend = (*quarantineSweepBackend)(nil)
var _ jobs.ForgetBackend = (*quarantineSweepBackend)(nil)
var _ jobs.FailedForgetBackend = (*quarantineSweepBackend)(nil)
var _ jobs.QuarantineBackend = (*quarantineSweepBackend)(nil)

func newQuarantineSweepBackend(t *testing.T, client *Client, key jobs.Key, backend *JobBackend) *quarantineSweepBackend {
	t.Helper()
	return &quarantineSweepBackend{
		t:         t,
		client:    client,
		key:       key,
		keys:      jobKeys(key),
		backend:   backend,
		workflows: make(map[jobs.WorkflowID]struct{}),
	}
}

func (w *quarantineSweepBackend) checkQuarantinedLocked(ctx context.Context, op string) {
	w.t.Helper()
	var after jobs.ExecutionID
	for {
		page, err := w.backend.JobQuarantined(ctx, w.key, jobs.QuarantineOptions{
			Limit: jobs.MaxListLimit,
			After: after,
		})
		if err != nil {
			w.t.Errorf("after %s: JobQuarantined failed: %v", op, err)
			return
		}
		if len(page.Records) != 0 {
			w.t.Errorf("after %s: JobQuarantined reported %d quarantined record(s) (first=%s)", op, len(page.Records), page.Records[0].ID)
			return
		}
		if page.Next.IsZero() {
			return
		}
		after = page.Next
	}
}

func (w *quarantineSweepBackend) fullSweepLocked(ctx context.Context, op string) {
	w.t.Helper()
	stats, err := w.backend.JobStats(ctx, w.key)
	if err != nil {
		w.t.Errorf("full sweep after %s: JobStats failed: %v", op, err)
	} else if stats.Quarantined != 0 {
		w.t.Errorf("full sweep after %s: JobStats reported %d quarantined record(s)", op, stats.Quarantined)
	}
	for _, state := range allJobStates {
		var after jobs.ExecutionID
		for {
			page, err := w.backend.JobList(ctx, w.key, jobs.ListOptions{
				Limit: jobs.MaxListLimit,
				State: state,
				After: after,
			})
			if err != nil {
				w.t.Errorf("full sweep after %s: JobList(state=%q) failed: %v", op, state, err)
				break
			}
			for _, rec := range page.Records {
				if !rec.Workflow.IsZero() {
					w.workflows[rec.Workflow] = struct{}{}
				}
			}
			if page.Next.IsZero() {
				break
			}
			after = page.Next
		}
	}
	for wid := range w.workflows {
		if _, err := w.backend.JobWorkflowStatus(ctx, w.key, wid); err != nil {
			w.t.Errorf("full sweep after %s: JobWorkflowStatus(%s) failed: %v", op, wid, err)
		}
	}
	w.checkQuarantinedLocked(ctx, op)
}

func (w *quarantineSweepBackend) checkAfterCallLocked(op string) {
	w.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pipe := driverOf(w.client).Pipeline()
	quarantineCmd := pipe.ZCard(ctx, w.keys[10])
	recordsCmd := pipe.HGetAll(ctx, w.keys[0])
	envelopesCmd := pipe.HGetAll(ctx, w.keys[9])
	workflowsCmd := pipe.HKeys(ctx, w.keys[6])
	if _, err := pipe.Exec(ctx); err != nil {
		w.t.Errorf("after %s: read storage snapshot failed: %v", op, err)
		return
	}
	if count, err := quarantineCmd.Result(); err != nil {
		w.t.Errorf("after %s: quarantine ZCard failed: %v", op, err)
	} else if count != 0 {
		w.t.Errorf("after %s: quarantine index has %d entry(ies)", op, count)
		w.checkQuarantinedLocked(ctx, op)
	}
	records, recErr := recordsCmd.Result()
	envelopes, envErr := envelopesCmd.Result()
	if recErr != nil {
		w.t.Errorf("after %s: records HGetAll failed: %v", op, recErr)
	} else if envErr != nil {
		w.t.Errorf("after %s: envelopes HGetAll failed: %v", op, envErr)
	} else {
		var changedJobs []string
		for idStr, raw := range records {
			if prev, ok := w.lastRecords[idStr]; !ok || prev != raw {
				changedJobs = append(changedJobs, idStr)
			} else if env, hasEnv := envelopes[idStr]; hasEnv {
				if prevEnv, ok := w.lastEnvelopes[idStr]; !ok || prevEnv != env {
					changedJobs = append(changedJobs, idStr)
				}
			}
		}
		for idStr, env := range envelopes {
			if _, hasRec := records[idStr]; !hasRec {
				if prevEnv, ok := w.lastEnvelopes[idStr]; !ok || prevEnv != env {
					changedJobs = append(changedJobs, idStr)
				}
			}
		}
		slices.Sort(changedJobs)
		w.lastRecords = records
		w.lastEnvelopes = envelopes
		for _, idStr := range changedJobs {
			if _, parseErr := model.ParseID[jobs.Execution](idStr); parseErr != nil {
				w.t.Errorf("after %s: invalid stored job id %q: %v", op, idStr, parseErr)
			}
		}
	}
	if wids, err := workflowsCmd.Result(); err != nil {
		w.t.Errorf("after %s: workflows HKeys failed: %v", op, err)
	} else {
		for _, widStr := range wids {
			wid, parseErr := model.ParseID[jobs.WorkflowExecution](widStr)
			if parseErr != nil {
				w.t.Errorf("after %s: invalid stored workflow id %q: %v", op, widStr, parseErr)
				continue
			}
			w.workflows[wid] = struct{}{}
		}
	}

	w.calls++
	if w.calls%quarantineFullSweepInterval == 0 {
		w.fullSweepLocked(ctx, op)
	}
}

func (w *quarantineSweepBackend) cleanupFullSweep() {
	w.t.Helper()
	w.opMu.Lock()
	defer w.opMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	w.fullSweepLocked(ctx, "cleanup")
}

func (w *quarantineSweepBackend) runChecked(ctx context.Context, op string, key jobs.Key, call func()) {
	w.t.Helper()
	if key != w.key {
		w.t.Errorf("%s: unexpected key %s (want %s)", op, key, w.key)
		call()
		return
	}
	w.opMu.Lock()
	defer w.opMu.Unlock()
	call()
	if ctx.Err() != nil {
		return
	}
	w.checkAfterCallLocked(op)
}

func (w *quarantineSweepBackend) DurableAcceptance() bool {
	return w.backend.DurableAcceptance()
}

func (w *quarantineSweepBackend) JobWakeup(key jobs.Key) <-chan struct{} {
	return w.backend.JobWakeup(key)
}

func (w *quarantineSweepBackend) JobQuarantined(ctx context.Context, key jobs.Key, options jobs.QuarantineOptions) (jobs.QuarantinePage, error) {
	return w.backend.JobQuarantined(ctx, key, options)
}

func (w *quarantineSweepBackend) JobEnqueue(ctx context.Context, key jobs.Key, envelope jobs.Envelope) (bool, error) {
	var inserted bool
	var err error
	w.runChecked(ctx, "JobEnqueue", key, func() {
		inserted, err = w.backend.JobEnqueue(ctx, key, envelope)
	})
	return inserted, err
}

func (w *quarantineSweepBackend) JobReserve(ctx context.Context, key jobs.Key, owner lease.Owner, ttl time.Duration) (value.Optional[jobs.Reservation], error) {
	var found value.Optional[jobs.Reservation]
	var err error
	w.runChecked(ctx, "JobReserve", key, func() {
		found, err = w.backend.JobReserve(ctx, key, owner, ttl)
	})
	return found, err
}

func (w *quarantineSweepBackend) JobStart(ctx context.Context, key jobs.Key, proof jobs.Ownership) (uint32, error) {
	var attempt uint32
	var err error
	w.runChecked(ctx, "JobStart", key, func() {
		attempt, err = w.backend.JobStart(ctx, key, proof)
	})
	return attempt, err
}

func (w *quarantineSweepBackend) JobRenew(ctx context.Context, key jobs.Key, proof jobs.Ownership, ttl time.Duration) (jobs.LeaseStatus, error) {
	var status jobs.LeaseStatus
	var err error
	w.runChecked(ctx, "JobRenew", key, func() {
		status, err = w.backend.JobRenew(ctx, key, proof, ttl)
	})
	return status, err
}

func (w *quarantineSweepBackend) JobFinish(ctx context.Context, key jobs.Key, proof jobs.Ownership, result jobs.Result) (jobs.State, jobs.Reason, error) {
	var state jobs.State
	var reason jobs.Reason
	var err error
	w.runChecked(ctx, "JobFinish", key, func() {
		state, reason, err = w.backend.JobFinish(ctx, key, proof, result)
	})
	return state, reason, err
}

func (w *quarantineSweepBackend) JobCancel(ctx context.Context, key jobs.Key, target jobs.Target) (bool, error) {
	var changed bool
	var err error
	w.runChecked(ctx, "JobCancel", key, func() {
		changed, err = w.backend.JobCancel(ctx, key, target)
	})
	return changed, err
}

func (w *quarantineSweepBackend) JobWorkflow(ctx context.Context, key jobs.Key, workflow jobs.WorkflowEnvelope) (bool, error) {
	var inserted bool
	var err error
	w.runChecked(ctx, "JobWorkflow", key, func() {
		inserted, err = w.backend.JobWorkflow(ctx, key, workflow)
	})
	return inserted, err
}

func (w *quarantineSweepBackend) JobCancelWorkflow(ctx context.Context, key jobs.Key, id jobs.WorkflowID) (bool, error) {
	var changed bool
	var err error
	w.runChecked(ctx, "JobCancelWorkflow", key, func() {
		changed, err = w.backend.JobCancelWorkflow(ctx, key, id)
	})
	return changed, err
}

func (w *quarantineSweepBackend) JobRetry(ctx context.Context, key jobs.Key, request jobs.RetryRequest) (bool, error) {
	var changed bool
	var err error
	w.runChecked(ctx, "JobRetry", key, func() {
		changed, err = w.backend.JobRetry(ctx, key, request)
	})
	return changed, err
}

func (w *quarantineSweepBackend) JobForget(ctx context.Context, key jobs.Key, target jobs.Target) (bool, error) {
	var changed bool
	var err error
	w.runChecked(ctx, "JobForget", key, func() {
		changed, err = w.backend.JobForget(ctx, key, target)
	})
	return changed, err
}

func (w *quarantineSweepBackend) JobForgetFailed(ctx context.Context, key jobs.Key, observed jobs.Record) (bool, error) {
	var changed bool
	var err error
	w.runChecked(ctx, "JobForgetFailed", key, func() {
		changed, err = w.backend.JobForgetFailed(ctx, key, observed)
	})
	return changed, err
}

func (w *quarantineSweepBackend) JobInspect(ctx context.Context, key jobs.Key, id jobs.ExecutionID) (value.Optional[jobs.Record], error) {
	var found value.Optional[jobs.Record]
	var err error
	w.runChecked(ctx, "JobInspect", key, func() {
		found, err = w.backend.JobInspect(ctx, key, id)
	})
	return found, err
}

func (w *quarantineSweepBackend) JobList(ctx context.Context, key jobs.Key, options jobs.ListOptions) (jobs.Page, error) {
	var page jobs.Page
	var err error
	w.runChecked(ctx, "JobList", key, func() {
		page, err = w.backend.JobList(ctx, key, options)
	})
	return page, err
}

func (w *quarantineSweepBackend) JobStats(ctx context.Context, key jobs.Key) (jobs.QueueStats, error) {
	var stats jobs.QueueStats
	var err error
	w.runChecked(ctx, "JobStats", key, func() {
		stats, err = w.backend.JobStats(ctx, key)
	})
	return stats, err
}

func (w *quarantineSweepBackend) JobWorkflowStatus(ctx context.Context, key jobs.Key, id jobs.WorkflowID) (value.Optional[jobs.WorkflowStatus], error) {
	var status value.Optional[jobs.WorkflowStatus]
	var err error
	w.runChecked(ctx, "JobWorkflowStatus", key, func() {
		status, err = w.backend.JobWorkflowStatus(ctx, key, id)
	})
	return status, err
}

// TestRedisJobsContractQuarantineSweep runs the shared job contract through a
// wrapper that verifies the quarantine index stays empty after every operation
// (including reads) and across a final full sweep.
func TestRedisJobsContractQuarantineSweep(t *testing.T) {
	jobtest.Run(t, func(t *testing.T, maxRetained int) jobtest.Fixture {
		config := jobs.DefaultQueueConfig()
		config.MaxRetained = maxRetained
		client, backend, key := jobFixtureWithConfig(t, config)
		wrapped := newQuarantineSweepBackend(t, client, key, backend)
		t.Cleanup(func() {
			if !t.Failed() {
				wrapped.cleanupFullSweep()
			}
		})
		keys := jobKeys(key)
		return jobtest.Fixture{
			Backend: wrapped,
			Key:     key,
			Advance: func(d time.Duration) {
				wrapped.opMu.Lock()
				defer wrapped.opMu.Unlock()
				now, err := driverOf(client).HGet(t.Context(), keys[4], "time").Int64()
				if err != nil {
					t.Fatal(err)
				}
				if err := driverOf(client).HSet(t.Context(), keys[4], "time", now+d.Milliseconds()).Err(); err != nil {
					t.Fatal(err)
				}
			},
			Expire: func(reservation jobs.Reservation) {
				wrapped.opMu.Lock()
				defer wrapped.opMu.Unlock()
				id := reservation.Envelope.ID().String()
				raw, err := driverOf(client).HGet(t.Context(), keys[0], id).Result()
				if err != nil {
					t.Fatal(err)
				}
				var record map[string]json.RawMessage
				if err := json.Unmarshal([]byte(raw), &record); err != nil {
					t.Fatal(err)
				}
				record["expiry"] = json.RawMessage("1")
				data, err := json.Marshal(record)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := driverOf(client).TxPipelined(t.Context(), func(pipe driver.Pipeliner) error {
					pipe.HSet(t.Context(), keys[0], id, data)
					pipe.ZAdd(t.Context(), keys[2], driver.Z{Score: 1, Member: id})
					return nil
				}); err != nil {
					t.Fatal(err)
				}
			},
		}
	})
}
