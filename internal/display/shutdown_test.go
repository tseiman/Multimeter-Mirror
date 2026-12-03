package display

import (
	"bufio"
	"context"
	"io"
	"net"
	"testing"
	"time"

	"github.com/tseiman/Multimeter-Mirror/internal/meter"
)

func TestStopClosesPrimaryAndSecondarySockets(t *testing.T) {
	e := NewEngine(func(Snapshot) {})
	ctx := e.begin()
	primary, primaryPeer := net.Pipe()
	defer primaryPeer.Close()
	secondary, secondaryPeer := net.Pipe()
	defer secondaryPeer.Close()
	e.mu.Lock()
	e.connection = meter.FromConn(primary)
	e.mu.Unlock()
	e.secondaryDial = func(context.Context, string) (*meter.Client, error) { return meter.FromConn(secondary), nil }
	dialCtx, cancel := context.WithCancel(ctx)
	_, err := e.dialSecondary(ctx, dialCtx, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	cancel() // Finishing the dial must not close a live session socket.
	e.mu.Lock()
	client := e.secondaryConnection
	e.mu.Unlock()
	if client == nil {
		t.Fatal("secondary connection lost after dial")
	}
	// Leave both queries waiting for a device reply; Stop must interrupt them.
	reads := make(chan error, 2)
	for i, connection := range []*meter.Client{e.connection, client} {
		go func(connection *meter.Client) { _, err := connection.TextTimeout("FETC?", time.Minute); reads <- err }(connection)
		peer := []net.Conn{primaryPeer, secondaryPeer}[i]
		_ = peer.SetReadDeadline(time.Now().Add(time.Second))
		if _, err := bufio.NewReader(peer).ReadString('\n'); err != nil {
			t.Fatal(err)
		}
	}
	done := make(chan struct{})
	go func() { e.Stop(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Stop blocked")
	}
	for _, peer := range []net.Conn{primaryPeer, secondaryPeer} {
		_ = peer.SetReadDeadline(time.Now().Add(time.Second))
		_, err := peer.Read(make([]byte, 1))
		if err != io.EOF {
			t.Fatalf("socket was not closed: %v", err)
		}
	}
	for i := 0; i < 2; i++ {
		select {
		case err := <-reads:
			if err == nil {
				t.Fatal("blocked query succeeded after close")
			}
		case <-time.After(time.Second):
			t.Fatal("query still blocked after Stop")
		}
	}
	if ctx.Err() == nil {
		t.Fatal("polling context not cancelled")
	}
	e.Stop() // Repeated close/quit callbacks must be harmless.
}

func TestStopRejectsSecondaryDialCompletingAfterShutdown(t *testing.T) {
	e := NewEngine(func(Snapshot) {})
	ctx := e.begin()
	socket, peer := net.Pipe()
	defer peer.Close()
	e.secondaryDial = func(context.Context, string) (*meter.Client, error) { e.Stop(); return meter.FromConn(socket), nil }
	if _, err := e.dialSecondary(ctx, ctx, "fixture"); err == nil {
		t.Fatal("late connection accepted")
	}
	_ = peer.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := peer.Read(make([]byte, 1)); err != io.EOF {
		t.Fatalf("late socket not closed: %v", err)
	}
}
