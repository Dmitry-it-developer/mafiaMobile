package httpapi

import (
	"testing"
	"time"
)

func TestCommandBucket(t *testing.T) {
	now := time.Unix(1000, 0)
	b := tokenBucket{tokens: wsCmdBurst}
	for i := 0; i < wsCmdBurst; i++ {
		if !b.take(now) {
			t.Fatalf("burst command %d rejected", i)
		}
	}
	if b.take(now) {
		t.Fatal("flood must be limited")
	}
	if !b.take(now.Add(time.Second / wsCmdPerSecond)) {
		t.Fatal("tokens must refill")
	}
}
