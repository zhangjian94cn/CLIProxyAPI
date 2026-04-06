package sessionmodel

import (
	"sync"
	"testing"
	"time"
)

func newTestStore() *Store {
	return &Store{mappings: make(map[string]Mapping)}
}

func TestSetAndGet(t *testing.T) {
	s := newTestStore()
	s.Set("session-1", "bailian/qwen3.5-plus")

	model, ok := s.Get("session-1")
	if !ok || model != "bailian/qwen3.5-plus" {
		t.Fatalf("expected bailian/qwen3.5-plus, got %q (ok=%v)", model, ok)
	}
}

func TestGetMissing(t *testing.T) {
	s := newTestStore()
	_, ok := s.Get("nonexistent")
	if ok {
		t.Fatal("expected not found")
	}
}

func TestSetOverwrite(t *testing.T) {
	s := newTestStore()
	s.Set("session-1", "model-a")
	s.Set("session-1", "model-b")

	model, ok := s.Get("session-1")
	if !ok || model != "model-b" {
		t.Fatalf("expected model-b, got %q", model)
	}

	m, _ := s.GetMapping("session-1")
	if m.CreatedAt.IsZero() {
		t.Fatal("expected non-zero CreatedAt")
	}
	if !m.UpdatedAt.After(m.CreatedAt) && !m.UpdatedAt.Equal(m.CreatedAt) {
		t.Fatal("expected UpdatedAt >= CreatedAt")
	}
}

func TestDelete(t *testing.T) {
	s := newTestStore()
	s.Set("session-1", "model-a")

	if !s.Delete("session-1") {
		t.Fatal("expected delete to return true")
	}
	if s.Delete("session-1") {
		t.Fatal("expected second delete to return false")
	}
	if _, ok := s.Get("session-1"); ok {
		t.Fatal("expected not found after delete")
	}
}

func TestList(t *testing.T) {
	s := newTestStore()
	s.Set("s1", "m1")
	s.Set("s2", "m2")

	list := s.List()
	if len(list) != 2 {
		t.Fatalf("expected 2 mappings, got %d", len(list))
	}
	if list["s1"].Model != "m1" || list["s2"].Model != "m2" {
		t.Fatal("unexpected mapping values")
	}

	// Verify it's a copy
	delete(list, "s1")
	if _, ok := s.Get("s1"); !ok {
		t.Fatal("deleting from returned list should not affect store")
	}
}

func TestCleanup(t *testing.T) {
	s := newTestStore()
	now := time.Now()

	s.mu.Lock()
	s.mappings["old"] = Mapping{Model: "m-old", CreatedAt: now.Add(-25 * time.Hour), UpdatedAt: now.Add(-25 * time.Hour)}
	s.mappings["fresh"] = Mapping{Model: "m-fresh", CreatedAt: now, UpdatedAt: now}
	s.mu.Unlock()

	removed := s.Cleanup(24 * time.Hour)
	if removed != 1 {
		t.Fatalf("expected 1 removed, got %d", removed)
	}

	if _, ok := s.Get("old"); ok {
		t.Fatal("expected old mapping to be removed")
	}
	if _, ok := s.Get("fresh"); !ok {
		t.Fatal("expected fresh mapping to remain")
	}
}

func TestLastSeen(t *testing.T) {
	s := newTestStore()

	id, ts := s.LastSeen()
	if id != "" || !ts.IsZero() {
		t.Fatal("expected empty last seen initially")
	}

	s.RecordLastSeen("session-abc")
	id, ts = s.LastSeen()
	if id != "session-abc" {
		t.Fatalf("expected session-abc, got %q", id)
	}
	if ts.IsZero() {
		t.Fatal("expected non-zero timestamp")
	}

	s.RecordLastSeen("session-xyz")
	id, _ = s.LastSeen()
	if id != "session-xyz" {
		t.Fatalf("expected session-xyz, got %q", id)
	}
}

func TestRecordLastSeenEmpty(t *testing.T) {
	s := newTestStore()
	s.RecordLastSeen("session-1")
	s.RecordLastSeen("") // should be ignored
	id, _ := s.LastSeen()
	if id != "session-1" {
		t.Fatalf("expected session-1 to remain, got %q", id)
	}
}

func TestConcurrency(t *testing.T) {
	s := newTestStore()
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			id := "session"
			if n%2 == 0 {
				s.Set(id, "model-a")
			} else {
				s.Get(id)
			}
		}(i)
	}
	wg.Wait()
}
