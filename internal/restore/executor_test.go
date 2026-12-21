package restore

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rootmyself/dcraft/internal/backup"
	"github.com/rootmyself/dcraft/internal/core"
	"github.com/rootmyself/dcraft/internal/data"
	"github.com/rootmyself/dcraft/internal/state"
)

func newBindSpaceExecution(t *testing.T, space SpaceChecker) (*Executor, ExecutionRequest, *fakeBackend, *faultBindDestination) {
	t.Helper()
	dest := newFaultBindDestination(t)
	artifact, manifest := buildBindArtifact(t, dest.root, dest.root, nil)
	parsed, err := ValidateArtifact(artifact, "")
	if err != nil {
		t.Fatalf("ValidateArtifact: %v", err)
	}
	if parsed.Manifest.Source.Kind != data.KindBind || len(manifest.Entries) == 0 {
		t.Fatalf("artifact = %+v", parsed)
	}
	backend := defaultBackend()
	backend.sources = []data.DataSource{{Kind: data.KindBind, Declared: dest.root, Name: dest.root, Services: []string{"app"}}}
	backend.runtime = []data.ServiceRuntime{{Service: "app", State: "running"}}
	backend.bindConsumers = map[string][]data.ContainerConsumer{
		dest.root: {{Name: "proj-app-1", Project: "proj", Service: "app", State: "running"}},
	}
	stateDir := t.TempDir()
	if err := os.Chmod(stateDir, 0o700); err != nil {
		t.Fatalf("chmod state dir: %v", err)
	}
	exec := &Executor{
		Backend: backend,
		Locks:   state.New(stateDir),
		Clock:   fixedClock{now: time.Unix(1700000000, 0)},
		Tool:    backup.Tool{Version: "test"},
		PID:     4242,
		Space:   space,
	}
	req := ExecutionRequest{
		Target: core.Target{ProjectDir: t.TempDir()}, ProjectName: "proj",
		Artifact: parsed, Destination: dest, SafetyDir: t.TempDir(),
		Affected: []string{"app"}, Running: []string{"app"},
	}
	return exec, req, backend, dest
}

func executeBindWithSpace(t *testing.T, ctx context.Context, space SpaceChecker) (ExecutionReport, error, *fakeBackend, *faultBindDestination) {
	t.Helper()
	exec, req, backend, dest := newBindSpaceExecution(t, space)
	report, err := exec.Execute(ctx, core.Invocation{Reporter: &stageReporter{}}, req)
	return report, err, backend, dest
}

func TestExecutorCancellationDuringSpaceCheckPreventsStopping(t *testing.T) {
	for _, tc := range []struct {
		name  string
		avail int64
		err   error
	}{
		{name: "checker success", avail: 1 << 30},
		{name: "checker failure", avail: 0, err: fmt.Errorf("df failed")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			space := &fakeSpace{available: tc.avail, err: tc.err, onCheck: cancel}
			_, err, backend, dest := executeBindWithSpace(t, ctx, space)
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("err = %v, want canceled", err)
			}
			if !space.ctxDone {
				t.Fatal("space checker did not receive the operation context")
			}
			if len(backend.events) != 0 {
				t.Fatalf("canceled check touched the backend: %v", backend.events)
			}
			if dest.emptyCalled {
				t.Fatal("canceled check progressed to replacement")
			}
		})
	}
}

func TestExecutorStalledDFCancellationReturnsPromptlyWithoutStopping(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "df-started")
	installFakeDF(t, stalledDFScript(marker))
	exec, req, backend, dest := newBindSpaceExecution(t, DiskSpace{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	type result struct {
		err error
	}
	done := make(chan result, 1)
	go func() {
		_, err := exec.Execute(ctx, core.Invocation{Reporter: &stageReporter{}}, req)
		done <- result{err: err}
	}()
	waitForFile(t, marker)
	cancel()
	select {
	case res := <-done:
		if !errors.Is(res.err, context.Canceled) {
			t.Fatalf("err = %v, want canceled", res.err)
		}
		if len(backend.events) != 0 {
			t.Fatalf("canceled check touched the backend: %v", backend.events)
		}
		if dest.emptyCalled {
			t.Fatal("canceled check progressed to replacement")
		}
	case <-time.After(750 * time.Millisecond):
		t.Fatal("stalled df cancellation did not return promptly")
	}
}

func TestExecutorSpaceTimeoutContinuesWithWarning(t *testing.T) {
	installFakeDF(t, "#!/bin/sh\ntrap '' TERM INT\nsleep 2\n"+
		"cat <<'EOF'\nFilesystem 1024-blocks Used Available Capacity Mounted on\n"+
		"/dev/disk1 1000 400 600 40% /tmp\nEOF\n")
	start := time.Now()
	exec, req, backend, dest := newBindSpaceExecution(t, DiskSpace{timeout: 100 * time.Millisecond})
	report, err := exec.Execute(context.Background(), core.Invocation{Reporter: &stageReporter{}}, req)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if elapsed > time.Second {
		t.Fatalf("space timeout took %s, want prompt continuation", elapsed)
	}
	if report.DataState != DataReplaced {
		t.Fatalf("data state = %s", report.DataState)
	}
	if len(report.Warnings) == 0 {
		t.Fatal("space timeout did not record a warning")
	}
	events := strings.Join(backend.events, ",")
	if !strings.Contains(events, "stop:app") || !dest.emptyCalled {
		t.Fatalf("timeout stopped continuation: events=%s empty=%v", events, dest.emptyCalled)
	}
}
