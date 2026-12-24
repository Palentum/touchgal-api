package syncsvc

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/touchgal/developer/backend/internal/model"
)

type fakeSyncRunner struct {
	errs  []error
	modes []string
	onRun func()
}

func (r *fakeSyncRunner) Run(_ context.Context, mode string) (*model.SyncRun, error) {
	r.modes = append(r.modes, mode)
	if r.onRun != nil {
		r.onRun()
	}
	if len(r.errs) > 0 {
		err := r.errs[0]
		r.errs = r.errs[1:]
		if err != nil {
			return nil, err
		}
	}
	return &model.SyncRun{Mode: mode, Status: "success"}, nil
}

func TestScheduledFullSyncRetriesUntilRunningSyncFinishes(t *testing.T) {
	var logs bytes.Buffer
	runner := &fakeSyncRunner{errs: []error{model.ErrSyncRunning, model.ErrSyncRunning, nil}}

	runFull(context.Background(), runner, time.Millisecond, zerolog.New(&logs))

	if got, want := len(runner.modes), 3; got != want {
		t.Fatalf("expected %d full sync attempts, got %d", want, got)
	}
	for _, mode := range runner.modes {
		if mode != ModeFull {
			t.Fatalf("expected only full sync attempts, got %v", runner.modes)
		}
	}
	if got := strings.Count(logs.String(), "sync waiting"); got != 1 {
		t.Fatalf("expected one waiting log, got %d in %s", got, logs.String())
	}
	if !strings.Contains(logs.String(), "sync finished") {
		t.Fatalf("expected finished log, got %s", logs.String())
	}
}

func TestScheduledFullSyncDoesNotRetryOtherErrors(t *testing.T) {
	var logs bytes.Buffer
	runner := &fakeSyncRunner{errs: []error{errors.New("source unavailable")}}

	runFull(context.Background(), runner, time.Millisecond, zerolog.New(&logs))

	if got := len(runner.modes); got != 1 {
		t.Fatalf("expected one full sync attempt, got %d", got)
	}
	if !strings.Contains(logs.String(), "source unavailable") {
		t.Fatalf("expected failure log, got %s", logs.String())
	}
}

func TestScheduledFullSyncStopsWaitingOnShutdown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	runner := &fakeSyncRunner{errs: []error{model.ErrSyncRunning}, onRun: cancel}

	done := make(chan struct{})
	go func() {
		runFull(ctx, runner, time.Hour, zerolog.Nop())
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("full sync kept waiting after context cancellation")
	}
	if got := len(runner.modes); got != 1 {
		t.Fatalf("expected one full sync attempt, got %d", got)
	}
}

func TestScheduledIncrementalSyncSkipsWhenAnotherRunIsActive(t *testing.T) {
	var logs bytes.Buffer
	runner := &fakeSyncRunner{errs: []error{model.ErrSyncRunning}}

	runIncremental(context.Background(), runner, zerolog.New(&logs))

	if got := len(runner.modes); got != 1 {
		t.Fatalf("expected one incremental sync attempt, got %d", got)
	}
	if !strings.Contains(logs.String(), "sync skipped") || strings.Contains(logs.String(), `"level":"error"`) {
		t.Fatalf("expected non-error skip log, got %s", logs.String())
	}
}
