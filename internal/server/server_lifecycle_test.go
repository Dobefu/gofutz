package server

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

// TestServerStartAndShutdown checks that Start returns once Shutdown is called,
// with http.ErrServerClosed, which is the normal way to stop the server.
func TestServerStartAndShutdown(t *testing.T) {
	t.Parallel()

	srv := NewServer("127.0.0.1", 0)

	done := make(chan error, 1)

	go func() {
		done <- srv.Start()
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		t.Fatalf("expected no error from Shutdown, got: %s", err.Error())
	}

	select {
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			t.Fatalf("expected http.ErrServerClosed, got %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Start did not return after Shutdown")
	}
}
