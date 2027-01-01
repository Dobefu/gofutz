package filewatcher

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
)

func TestHandleFileEvents(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	watcher, err := fsnotify.NewWatcher()

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	defer func() { _ = watcher.Close() }()

	if err := watcher.Add(dir); err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	fw := &FileWatcher{ // nolint:exhaustruct_v5
		watcher:   watcher,
		listeners: make([]func(string, string), 0),
		stopCh:    make(chan struct{}),
	}

	received := make(chan string, 10)
	fw.AddListener(func(path, _ string) {
		received <- path
	})

	done := make(chan struct{})

	go func() {
		fw.handleFileEvents()
		close(done)
	}()

	target := filepath.Join(dir, "a.go")

	if err := os.WriteFile(target, []byte("package a\n"), 0600); err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	timeout := time.After(5 * time.Second)

	for {
		select {
		case path := <-received:
			if strings.HasSuffix(path, "a.go") {
				close(fw.stopCh)
				<-done

				return
			}
		case <-timeout:
			t.Fatalf("expected a listener to be called for a.go")
		}
	}
}

func TestHandleFileEventsStopsWhenWatcherCloses(t *testing.T) {
	t.Parallel()

	watcher, err := fsnotify.NewWatcher()

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	fw := &FileWatcher{ // nolint:exhaustruct_v5
		watcher:   watcher,
		listeners: make([]func(string, string), 0),
		stopCh:    make(chan struct{}),
	}

	done := make(chan struct{})

	go func() {
		fw.handleFileEvents()
		close(done)
	}()

	_ = watcher.Close()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("expected handleFileEvents to return when the watcher closes")
	}
}

func TestHandleFileEventsStopsOnStop(t *testing.T) {
	t.Parallel()

	watcher, err := fsnotify.NewWatcher()

	if err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	defer func() { _ = watcher.Close() }()

	fw := &FileWatcher{ // nolint:exhaustruct_v5
		watcher:   watcher,
		listeners: make([]func(string, string), 0),
		stopCh:    make(chan struct{}),
	}

	done := make(chan struct{})

	go func() {
		fw.handleFileEvents()
		close(done)
	}()

	close(fw.stopCh)

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("expected handleFileEvents to return when stopped")
	}
}
