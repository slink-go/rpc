package rpc

import (
	"context"
	"testing"
	"time"
)

// TestCancelProcessor_CancelUnknown guards against the deadlock where Cancel
// for an unknown requestId returned without unlocking the processor mutex,
// permanently wedging every subsequent Register/Unregister/Cancel.
func TestCancelProcessor_CancelUnknown(t *testing.T) {
	p := newRpcCancelProcessor()

	p.Register("req-1", func() {})

	if _, err := p.Cancel("unknown"); err != nil {
		t.Fatalf("Cancel(unknown): unexpected error: %v", err)
	}

	// If the mutex leaked, any of the following calls would block forever.
	type result struct {
		err  error
		done bool
	}
	errCh := make(chan result, 1)
	go func() {
		var r result
		p.Register("req-2", func() {})
		if _, err := p.Cancel("req-1"); err != nil {
			r.err = err
		}
		select {
		case errCh <- r:
		default:
		}
	}()

	select {
	case r := <-errCh:
		if r.err != nil {
			t.Fatalf("Cancel(req-1) after Cancel(unknown): unexpected error: %v", r.err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("CancelProcessor remains locked after Cancel(unknown): deadlock")
	}
}

// TestCancelProcessor_RegisterCancelsExisting mirrors the original overwrite
// semantics: a second Register for the same id replaces the previous entry.
func TestCancelProcessor_RegisterOverwrites(t *testing.T) {
	p := newRpcCancelProcessor()

	called := 0
	p.Register("req-1", func() { called++ })
	p.Register("req-1", func() { called = called + 10 })

	if _, err := p.Cancel("req-1"); err != nil {
		t.Fatalf("Cancel(req-1): %v", err)
	}
	if called != 10 {
		t.Fatalf("Cancel invoked the stale cancel func; called=%d, want 10", called)
	}
}

// TestCancelProcessor_ContextRoundTrip makes sure the cancel func is wired
// through Register and actually cancels a derived context on Cancel.
func TestCancelProcessor_ContextRoundTrip(t *testing.T) {
	p := newRpcCancelProcessor()

	ctx, cancel := context.WithCancel(context.Background())
	p.Register("req-1", cancel)

	if _, err := p.Cancel("req-1"); err != nil {
		t.Fatalf("Cancel(req-1): %v", err)
	}
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("context was not cancelled after Cancel")
	}
}
