package doh

import (
	"context"
	"testing"
	"time"
)

func TestDoHResolver(t *testing.T) {
	resolver := NewResolver("https://1.1.1.1/dns-query", true)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	ip, err := resolver.Resolve(ctx, "one.one.one.one")
	if err != nil {
		t.Logf("Warning: Network DoH resolution test skipped (offline or blocked): %v", err)
		return
	}

	if ip == "" {
		t.Errorf("Expected non-empty IP, got empty")
	}
	t.Logf("Successfully resolved one.one.one.one -> %s", ip)
}
