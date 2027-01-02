package websocket

import (
	"slices"
	"testing"
)

func TestSetGoTestFlags(t *testing.T) { // nolint:paralleltest // changes global state
	t.Cleanup(func() { SetGoTestFlags(nil) })

	SetGoTestFlags([]string{"-race"})

	if !slices.Equal(goTestFlags, []string{"-race"}) {
		t.Fatalf("expected the flags to be set, got %v", goTestFlags)
	}
}
