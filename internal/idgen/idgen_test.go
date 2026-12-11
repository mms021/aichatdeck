package idgen

import (
	"regexp"
	"strings"
	"testing"
)

var uuidRE = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func TestUUIDv4Format(t *testing.T) {
	for range 1000 {
		if u := UUIDv4(); !uuidRE.MatchString(u) {
			t.Fatalf("not a v4 UUID: %q", u)
		}
	}
}

// Every agent, task, message and verification attempt gets an ID.
func BenchmarkNew(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		_ = New("task")
	}
}

func TestNewPrefix(t *testing.T) {
	id := New("task")
	if !strings.HasPrefix(id, "task-") || !uuidRE.MatchString(id[len("task-"):]) {
		t.Fatalf("bad id: %q", id)
	}
}
