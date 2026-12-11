package httpapi

import (
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

// Agents need to see their own budget to pace themselves instead of guessing
// until they hit 429 (RFC-1100 §13).
func TestLimiterExposesRemainingBudget(t *testing.T) {
	l := newLimiter(2, time.Minute)

	w := httptest.NewRecorder()
	ok, remaining, resetAt := l.allow("agent-1")
	setLimitHeaders(w, l.max, remaining, resetAt)
	if !ok || remaining != 1 {
		t.Fatalf("first call: ok=%v remaining=%d, want ok=true remaining=1", ok, remaining)
	}
	if got := w.Header().Get("X-RateLimit-Limit"); got != "2" {
		t.Errorf("X-RateLimit-Limit = %q, want 2", got)
	}
	if got := w.Header().Get("X-RateLimit-Remaining"); got != "1" {
		t.Errorf("X-RateLimit-Remaining = %q, want 1", got)
	}
	if got, _ := strconv.ParseInt(w.Header().Get("X-RateLimit-Reset"), 10, 64); got < time.Now().Unix() {
		t.Errorf("X-RateLimit-Reset = %v, want a time in the future", got)
	}

	l.allow("agent-1")
	ok, remaining, _ = l.allow("agent-1")
	if ok || remaining != 0 {
		t.Fatalf("over-budget call: ok=%v remaining=%d, want ok=false remaining=0", ok, remaining)
	}
}

// The limiter sits in front of every authenticated request behind one mutex.
// Parallel with many keys shows the cost of that lock under contention.
func BenchmarkLimiterAllow(b *testing.B) {
	keys := make([]string, 1024)
	for i := range keys {
		keys[i] = "agent-" + strconv.Itoa(i)
	}
	b.Run("serial", func(b *testing.B) {
		l := newLimiter(1<<30, time.Minute)
		i := 0
		for b.Loop() {
			l.allow(keys[i&1023])
			i++
		}
	})
	b.Run("parallel", func(b *testing.B) {
		l := newLimiter(1<<30, time.Minute)
		b.RunParallel(func(pb *testing.PB) {
			i := 0
			for pb.Next() {
				l.allow(keys[i&1023])
				i++
			}
		})
	})
}
