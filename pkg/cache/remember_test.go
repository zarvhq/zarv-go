package cache

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRememberLoadsOnceAndCaches(t *testing.T) {
	ctx := context.Background()
	g := NewGroup(NewMemory(10))
	var calls int
	load := func(context.Context) (item, time.Duration, error) { calls++; return item{7}, time.Hour, nil }

	for i := 0; i < 3; i++ {
		v, err := Remember(ctx, g, "k", load)
		if err != nil || v.N != 7 {
			t.Fatalf("%+v %v", v, err)
		}
	}
	if calls != 1 {
		t.Fatalf("loaded %d times, want 1", calls)
	}
}

func TestRememberLoaderChoosesTheTTL(t *testing.T) {
	ctx := context.Background()
	m := NewMemory(10)
	now := time.Unix(1000, 0)
	m.now = func() time.Time { return now }
	g := NewGroup(m)
	g.jitter = 0

	var calls int
	short := func(context.Context) (item, time.Duration, error) { calls++; return item{}, time.Minute, nil }
	_, _ = Remember(ctx, g, "miss", short)
	now = now.Add(2 * time.Minute)
	_, _ = Remember(ctx, g, "miss", short)
	if calls != 2 {
		t.Fatalf("a short-lived answer must be loaded again once it lapses: %d", calls)
	}

	none := func(context.Context) (item, time.Duration, error) { calls++; return item{}, 0, nil }
	_, _ = Remember(ctx, g, "never", none)
	_, _ = Remember(ctx, g, "never", none)
	if calls != 4 {
		t.Fatalf("a ttl of 0 must store nothing: %d", calls)
	}
}

func TestRememberDoesNotStoreAnError(t *testing.T) {
	ctx := context.Background()
	g := NewGroup(NewMemory(10))
	boom := errors.New("boom")
	if _, err := Remember(ctx, g, "k", func(context.Context) (item, time.Duration, error) { return item{}, time.Hour, boom }); !errors.Is(err, boom) {
		t.Fatalf("%v", err)
	}
	v, err := Remember(ctx, g, "k", func(context.Context) (item, time.Duration, error) { return item{3}, time.Hour, nil })
	if err != nil || v.N != 3 {
		t.Fatalf("a failed load must not poison the key: %+v %v", v, err)
	}
}

func TestRememberJoinsConcurrentLoads(t *testing.T) {
	ctx := context.Background()
	g := NewGroup(NewMemory(10))
	var calls atomic.Int32
	release := make(chan struct{})
	load := func(context.Context) (item, time.Duration, error) {
		calls.Add(1)
		<-release
		return item{1}, time.Hour, nil
	}
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, _ = Remember(ctx, g, "k", load) }()
	}
	time.Sleep(50 * time.Millisecond)
	close(release)
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("loaded %d times, want 1", calls.Load())
	}
}

func TestRememberRefusesTwoTypesOnOneKey(t *testing.T) {
	ctx := context.Background()
	g := NewGroup(failing{}) // nothing is stored, so both calls load
	release := make(chan struct{})
	started := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, _ = Remember(ctx, g, "k", func(context.Context) (item, time.Duration, error) {
			close(started)
			<-release
			return item{1}, 0, nil
		})
	}()
	<-started
	errc := make(chan error, 1)
	go func() {
		_, err := Remember(ctx, g, "k", func(context.Context) (string, time.Duration, error) { return "x", 0, nil })
		errc <- err
	}()
	time.Sleep(50 * time.Millisecond) // let the second caller join the load in flight
	close(release)
	wg.Wait()
	if err := <-errc; err == nil {
		t.Fatal("two types on one key in flight must be an error, not a panic")
	}
}

func TestSpreadStaysNearTheTTL(t *testing.T) {
	for i := 0; i < 200; i++ {
		got := spread(time.Hour, 0.1)
		if got < 54*time.Minute || got > 66*time.Minute {
			t.Fatalf("spread out of +-10%%: %v", got)
		}
	}
	if spread(time.Hour, 0) != time.Hour {
		t.Fatal("no jitter means no change")
	}
}

func TestGetTyped(t *testing.T) {
	ctx := context.Background()
	m := NewMemory(10)
	if _, ok, err := Get[item](ctx, m, "k"); ok || err != nil {
		t.Fatal("miss")
	}
	_ = m.Set(ctx, "k", item{9}, time.Hour)
	if v, ok, _ := Get[item](ctx, m, "k"); !ok || v.N != 9 {
		t.Fatalf("%+v %v", v, ok)
	}
}

func TestBestEffortReportsEachSwallowedError(t *testing.T) {
	ctx := context.Background()
	var ops []string
	c := BestEffort(failing{}, nil, WithOnError(func(op string, _ error) { ops = append(ops, op) }))
	var got item
	_, _ = c.Get(ctx, "k", &got)
	_ = c.Set(ctx, "k", item{}, time.Minute)
	_, _ = c.Add(ctx, "k", item{}, time.Minute)
	_ = c.Delete(ctx, "k")
	if len(ops) != 4 || ops[0] != "get" || ops[3] != "delete" {
		t.Fatalf("%v", ops)
	}
}
