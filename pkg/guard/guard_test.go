// Tests that a panicking job is reported and never stops the jobs around it.
package guard

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestDoReportsPanicAndReturns(t *testing.T) {
	core, logs := observer.New(zap.ErrorLevel)
	if Do(zap.New(core), "boss", func() { panic("boom") }) {
		t.Fatal("a panicking job must not count as done")
	}
	entries := logs.All()
	if len(entries) != 1 {
		t.Fatalf("want one log line, got %d", len(entries))
	}
	fields := entries[0].ContextMap()
	if fields["job"] != "boss" || fields["panic"] != "boom" || fields["stack"] == "" {
		t.Fatalf("log line lacks details: %v", fields)
	}
	if !Do(nil, "fine", func() {}) || Do(nil, "no logger", func() { panic(1) }) {
		t.Fatal("wrong result without a logger")
	}
}

func TestEveryKeepsTickingAfterPanic(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var rounds atomic.Int32
	done := make(chan struct{})
	go func() {
		defer close(done)
		Every(ctx, nil, "event", time.Millisecond, func() {
			if rounds.Add(1) >= 3 {
				cancel()
			}
			panic("every round fails")
		})
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the loop did not survive its panics")
	}
	if rounds.Load() < 3 {
		t.Fatalf("only %d rounds ran", rounds.Load())
	}
}

func TestGoSurvivesPanic(t *testing.T) {
	ran := make(chan struct{})
	Go(nil, "push", func() {
		defer close(ran)
		panic("lost connection")
	})
	<-ran
}
