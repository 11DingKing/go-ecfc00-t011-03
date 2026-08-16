package worker

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"reserve-patrol/internal/notify"
	"reserve-patrol/internal/service"
	"reserve-patrol/internal/store"
)

// TestStartStopsWhenContextCancelled runs the background worker and then cancels
// its context, the way a shutdown signal does. Start must return promptly so the
// process can exit gracefully.
func TestStartStopsWhenContextCancelled(t *testing.T) {
	svc := service.New(store.New(""), notify.NewInMemory())
	w := New(svc, 5*time.Millisecond, slog.New(slog.NewTextHandler(io.Discard, nil)))

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		w.Start(ctx)
	}()

	// Let the worker complete at least one poll before shutting it down.
	time.Sleep(30 * time.Millisecond)
	cancel()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Start did not return within 2s after its context was cancelled")
	}
}
