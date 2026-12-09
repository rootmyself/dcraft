package tui

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/rootmyself/dcraft/internal/core"
)

// liveFanoutScreen builds the log screen through setupLive, after measuring the
// band as the first WindowSizeMsg does, so the test drives the fanout the
// feature's goroutine actually receives.
func liveFanoutScreen(t *testing.T, services ...string) (*Model, *fanout) {
	t.Helper()
	live := streamingLogs(t, func(context.Context, core.Invocation) (any, error) { return nil, nil })
	m := newTestModel(t, live)
	m.theme = *plainTheme()
	m.active = live
	m.phase = phaseLoading
	m.target = core.TargetRequest{Path: "/work"}
	m.req = core.Request{Feature: "logs", Target: m.target, Services: services}
	resize(t, m, 100, 30)
	m.setupLive(live)
	fan, ok := m.req.IO.Fanout.(*fanout)
	if !ok {
		t.Fatalf("live fanout = %T, want *fanout", m.req.IO.Fanout)
	}
	return m, fan
}

// Each service's goroutine streams its output and reports its exit while the
// render loop draws the tab row. -race must find no unordered access to the
// stream state, the fanout's stream list or the size it was handed.
func TestLiveLogStreamDoneIsRaceFree(t *testing.T) {
	m, fan := liveFanoutScreen(t, "api", "db", "web")
	names := []string{"api", "db", "web"}
	failures := map[string]error{"db": errors.New("exit status 1")}
	startSize := fan.Stream("api")

	stopRender := make(chan struct{})
	renderDone := make(chan struct{})
	go func() {
		defer close(renderDone)
		for {
			select {
			case <-stopRender:
				return
			default:
				_ = m.liveTabRow()
				runtime.Gosched()
			}
		}
	}()

	start := make(chan struct{})
	var streams sync.WaitGroup
	for _, name := range names {
		streams.Add(1)
		go func(name string) {
			defer streams.Done()
			<-start
			io := fan.Stream(name)
			if io.Stdout == nil {
				t.Errorf("stream %q has no writer", name)
				return
			}
			fmt.Fprintf(io.Stdout, "%s-line\n", name)
			fan.StreamDone(name, failures[name])
		}(name)
	}
	close(start)
	streams.Wait()
	close(stopRender)
	<-renderDone

	// A resize after the run started must not change the size the fanout already
	// handed the feature: Stream reads its snapshot, never the model.
	resize(t, m, 120, 40)
	if got := fan.Stream("api"); got.Width != startSize.Width || got.Height != startSize.Height {
		t.Fatalf("fanout size after resize = %dx%d, want the setup size %dx%d",
			got.Width, got.Height, startSize.Width, startSize.Height)
	}
	row := m.liveTabRow()
	if !strings.Contains(row, "api · 종료") {
		t.Fatalf("a clean exit is not labelled: %q", row)
	}
	if !strings.Contains(row, "db · 실패") {
		t.Fatalf("a failed stream is not labelled: %q", row)
	}
	if !strings.Contains(row, "web · 종료") {
		t.Fatalf("a clean exit is not labelled: %q", row)
	}
}

// Detaching clears the screen while a stream may still be reporting its exit.
// The fanout and the close must not touch each other's state without a lock.
func TestLiveCloseDoesNotRaceWithStreamDone(t *testing.T) {
	m, fan := liveFanoutScreen(t, "api", "db")
	start := make(chan struct{})
	var streams sync.WaitGroup
	for _, name := range []string{"api", "db"} {
		streams.Add(1)
		go func(name string) {
			defer streams.Done()
			<-start
			if io := fan.Stream(name); io.Stdout != nil {
				fan.StreamDone(name, nil)
			}
		}(name)
	}
	close(start)
	m.closeLive()
	streams.Wait()
}
