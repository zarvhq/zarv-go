package cache

import (
	"context"
	"errors"
	"testing"
	"time"
)

type item struct{ N int }

func TestMemory(t *testing.T) {
	ctx := context.Background()
	m := NewMemory(2)
	now := time.Unix(1000, 0)
	m.now = func() time.Time { return now }

	var got item
	if ok, err := m.Get(ctx, "a", &got); ok || err != nil {
		t.Fatalf("empty cache: ok=%v err=%v", ok, err)
	}
	if err := m.Set(ctx, "a", item{1}, time.Minute); err != nil {
		t.Fatal(err)
	}
	if ok, _ := m.Get(ctx, "a", &got); !ok || got.N != 1 {
		t.Fatalf("got %v %+v", ok, got)
	}
	if ok, _ := m.Add(ctx, "a", item{2}, time.Minute); ok {
		t.Fatal("Add over a live key must not store")
	}
	now = now.Add(2 * time.Minute)
	if ok, _ := m.Get(ctx, "a", &got); ok {
		t.Fatal("an expired entry must read as a miss")
	}
	if ok, _ := m.Add(ctx, "a", item{3}, 0); !ok {
		t.Fatal("Add over an expired key must store")
	}
	now = now.Add(24 * time.Hour)
	if ok, _ := m.Get(ctx, "a", &got); !ok || got.N != 3 {
		t.Fatal("ttl 0 means no expiry")
	}
	_ = m.Delete(ctx, "a")
	if ok, _ := m.Get(ctx, "a", &got); ok {
		t.Fatal("deleted")
	}
}

func TestMemoryStaysBounded(t *testing.T) {
	ctx := context.Background()
	m := NewMemory(3)
	for i := 0; i < 10; i++ {
		_ = m.Set(ctx, string(rune('a'+i)), item{i}, time.Hour)
	}
	if len(m.entries) > 3 {
		t.Fatalf("holds %d entries, max 3", len(m.entries))
	}
}

func TestMemoryNeverEvictsALock(t *testing.T) {
	ctx := context.Background()
	m := NewMemory(2)
	if ok, err := m.Add(ctx, "lock", item{1}, time.Hour); !ok || err != nil {
		t.Fatalf("Add: %v %v", ok, err)
	}
	for i := 0; i < 20; i++ { // plain entries churn through the one free slot
		_ = m.Set(ctx, string(rune('a'+i)), item{i}, time.Hour)
	}
	if ok, _ := m.Add(ctx, "lock", item{2}, time.Hour); ok {
		t.Fatal("a held lock must survive eviction pressure")
	}
	// Full of locks: nothing may be evicted, so a new key is refused.
	if ok, err := m.Add(ctx, "lock2", item{1}, time.Hour); !ok || err != nil {
		t.Fatalf("second lock: %v %v", ok, err)
	}
	if err := m.Set(ctx, "x", item{1}, time.Hour); !errors.Is(err, ErrFull) {
		t.Fatalf("want ErrFull, got %v", err)
	}
	if ok, err := m.Add(ctx, "lock3", item{1}, time.Hour); ok || !errors.Is(err, ErrFull) {
		t.Fatalf("want ErrFull, got %v %v", ok, err)
	}
}

func TestMemorySetOnALockKeepsItALock(t *testing.T) {
	ctx := context.Background()
	m := NewMemory(2)
	_, _ = m.Add(ctx, "lock", item{1}, time.Hour)
	_ = m.Set(ctx, "lock", item{2}, time.Hour)
	for i := 0; i < 20; i++ {
		_ = m.Set(ctx, string(rune('a'+i)), item{i}, time.Hour)
	}
	if ok, _ := m.Add(ctx, "lock", item{3}, time.Hour); ok {
		t.Fatal("a lock overwritten by Set must still hold")
	}
}

type failing struct{}

func (failing) Get(context.Context, string, any) (bool, error)        { return false, errors.New("down") }
func (failing) Set(context.Context, string, any, time.Duration) error { return errors.New("down") }
func (failing) Add(context.Context, string, any, time.Duration) (bool, error) {
	return false, errors.New("down")
}
func (failing) Delete(context.Context, string) error { return errors.New("down") }

func TestBestEffortReadsAnOutageAsAMiss(t *testing.T) {
	ctx := context.Background()
	c := BestEffort(failing{}, nil)
	var got item
	if ok, err := c.Get(ctx, "k", &got); ok || err != nil {
		t.Fatalf("Get: ok=%v err=%v", ok, err)
	}
	if err := c.Set(ctx, "k", item{1}, time.Minute); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if ok, err := c.Add(ctx, "k", item{1}, time.Minute); ok || err != nil {
		t.Fatalf("Add: ok=%v err=%v", ok, err)
	}
	if err := c.Delete(ctx, "k"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
}
