package middleware

import (
	"testing"
)

func TestDecrementIP(t *testing.T) {
	const ip = "192.0.2.1"

	// A timer that runs after the entry was already removed must not panic.
	ipMap.Delete(ip)
	decrementIP(ip)

	// A value that is not a count must not panic either.
	ipMap.Store(ip, "unexpected")
	decrementIP(ip)
	if val, ok := ipMap.Load(ip); !ok || val != "unexpected" {
		t.Fatalf("non-integer value changed: %v, ok=%v", val, ok)
	}
	ipMap.Delete(ip)

	// A stored count is lowered, then removed once it reaches zero.
	ipMap.Store(ip, 1)
	decrementIP(ip)
	if val, ok := ipMap.Load(ip); !ok || val != 0 {
		t.Fatalf("after one decrement: %v, ok=%v", val, ok)
	}

	decrementIP(ip)
	if _, ok := ipMap.Load(ip); ok {
		t.Fatalf("entry still present after reaching zero")
	}

	// A second timer after removal is a no-op.
	decrementIP(ip)
}
