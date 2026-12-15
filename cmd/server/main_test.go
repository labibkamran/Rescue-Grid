// Tests for starting and stopping the server. Internal test (package main) because a command exposes no importable
// API; the data directory comes from worldtest.

package main

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/labibkamran/Rescue-Grid/internal/world/worldtest"
)

func TestRunFailsWhenPortIsTaken(t *testing.T) {
	dir := worldtest.WriteDir(t, worldtest.Bases)
	taken, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer taken.Close()

	err = run(context.Background(), config{addr: taken.Addr().String(), dataDir: dir, webDir: t.TempDir(), tick: time.Second})

	if err == nil || !strings.Contains(err.Error(), "address already in use") {
		t.Errorf("run on a taken port = %v, want an address-in-use error", err)
	}
}

func TestRunShutsDownWhenContextIsCancelled(t *testing.T) {
	dir := worldtest.WriteDir(t, worldtest.Bases)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := run(ctx, config{addr: "127.0.0.1:0", dataDir: dir, webDir: t.TempDir(), tick: time.Millisecond}); err != nil {
		t.Errorf("run after cancel = %v, want clean shutdown", err)
	}
}
