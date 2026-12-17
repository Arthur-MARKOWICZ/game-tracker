package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestSyncAllContinuesAfterFailure(t *testing.T) {
	var got []string
	list := func(context.Context) ([]user, error) { return []user{{ID: "a"}, {ID: "b"}}, nil }
	syncAll(context.Background(), list, func(_ context.Context, u user) error {
		got = append(got, u.ID)
		if u.ID == "a" {
			return errors.New("boom")
		}
		return nil
	})
	if len(got) != 2 || got[1] != "b" {
		t.Fatalf("got %v", got)
	}
}

func TestRunSyncLoopStopsOnCancelAndRepeats(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	runs := 0
	list := func(context.Context) ([]user, error) { return []user{{ID: "a"}}, nil }
	done := make(chan struct{})
	go func() {
		runSyncLoop(ctx, time.Millisecond, list, func(context.Context, user) error {
			if runs++; runs == 3 {
				cancel()
			}
			return nil
		})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("loop did not stop")
	}
	if runs != 3 {
		t.Fatalf("runs=%d", runs)
	}
}
