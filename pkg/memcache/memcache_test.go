package memcache

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"math"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type item struct{ N int }

// fakeServer speaks enough of the memcached text protocol (get, set, add, delete, version)
// for gomemcache, and records the expiry each store carried.
type fakeServer struct {
	mu   sync.Mutex
	data map[string][]byte
	exp  map[string]int
}

func serve(t *testing.T) (*fakeServer, string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	s := &fakeServer{data: map[string][]byte{}, exp: map[string]int{}}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go s.handle(conn)
		}
	}()
	return s, ln.Addr().String()
}

func reply(w io.Writer, format string, args ...any) { _, _ = fmt.Fprintf(w, format, args...) }

func (s *fakeServer) handle(conn net.Conn) {
	defer func() { _ = conn.Close() }()
	r := bufio.NewReader(conn)
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		switch f[0] {
		case "version":
			reply(conn, "VERSION fake\r\n")
		case "get", "gets":
			s.mu.Lock()
			for _, k := range f[1:] {
				if v, ok := s.data[k]; ok {
					reply(conn, "VALUE %s 0 %d\r\n%s\r\n", k, len(v), v)
				}
			}
			s.mu.Unlock()
			reply(conn, "END\r\n")
		case "set", "add":
			if !s.store(conn, r, f) {
				return
			}
		case "delete":
			s.mu.Lock()
			_, ok := s.data[f[1]]
			delete(s.data, f[1])
			s.mu.Unlock()
			if ok {
				reply(conn, "DELETED\r\n")
			} else {
				reply(conn, "NOT_FOUND\r\n")
			}
		}
	}
}

func TestRoundTrip(t *testing.T) {
	srv, addr := serve(t)
	c, err := New(Config{Addrs: []string{addr}, Prefix: "svc:"})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := c.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	var got item
	if ok, err := c.Get(ctx, "k", &got); ok || err != nil {
		t.Fatalf("miss: ok=%v err=%v", ok, err)
	}
	if err := c.Set(ctx, "k", item{5}, time.Minute); err != nil {
		t.Fatal(err)
	}
	if ok, _ := c.Get(ctx, "k", &got); !ok || got.N != 5 {
		t.Fatalf("%v %+v", ok, got)
	}
	if _, ok := srv.data["svc:k"]; !ok || srv.exp["svc:k"] != 60 {
		t.Fatalf("prefix or expiry wrong: %v %d", srv.data, srv.exp["svc:k"])
	}
	if ok, _ := c.Add(ctx, "k", item{6}, time.Minute); ok {
		t.Fatal("Add over a live key must not store")
	}
	if ok, err := c.Add(ctx, "lock", item{1}, time.Minute); !ok || err != nil {
		t.Fatalf("Add: ok=%v err=%v", ok, err)
	}
	if err := c.Delete(ctx, "k"); err != nil {
		t.Fatal(err)
	}
	if err := c.Delete(ctx, "k"); err != nil {
		t.Fatalf("deleting a missing key is not an error: %v", err)
	}
}

func TestExpiry(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	cases := []struct {
		ttl  time.Duration
		want int32
	}{
		{0, 0},
		{-time.Second, 0},
		{time.Millisecond, 1}, // under a second must not become "never"
		{90 * time.Second, 90},
		{30 * 24 * time.Hour, 30 * 24 * 3600},
		{31 * 24 * time.Hour, 1_800_000_000 + 31*24*3600}, // absolute past 30 days
		{20 * 365 * 24 * time.Hour, math.MaxInt32},        // a unix time past 2038 is capped
	}
	for _, c := range cases {
		if got := expiry(c.ttl, now); got != c.want {
			t.Errorf("expiry(%v) = %d, want %d", c.ttl, got, c.want)
		}
	}
}

func TestKeyStaysInsideMemcachedRules(t *testing.T) {
	c, _ := New(Config{Addrs: []string{"127.0.0.1:1"}, Prefix: "p:"})
	if got := c.key("plain"); got != "p:plain" {
		t.Fatal(got)
	}
	long := strings.Repeat("x", 300)
	a, b := c.key(long+"a"), c.key(long+"b")
	if len(a) > maxKeyLen || a == b || !strings.HasPrefix(a, "p:") {
		t.Fatalf("long keys must hash and not collide: %d %v", len(a), a == b)
	}
	if k := c.key("has space"); strings.ContainsAny(k, " \n\t") {
		t.Fatalf("whitespace must not reach memcached: %q", k)
	}
	// A caller's key shaped like a hash must not land on another key's hash.
	hashed := c.key(long)
	if forged := c.key(strings.TrimPrefix(hashed, "p:")); forged == hashed {
		t.Fatal("a verbatim key equal to a hashed one would poison it")
	}
}

func TestFromEnvAndEnabled(t *testing.T) {
	t.Setenv("MEMCACHED_ADDRS", " a:11211, b:11211 ,,")
	c := FromEnv()
	if !c.Enabled() || len(c.Addrs) != 2 || c.Addrs[1] != "b:11211" {
		t.Fatalf("%+v", c)
	}
	t.Setenv("MEMCACHED_ADDRS", "")
	if FromEnv().Enabled() {
		t.Fatal("no addresses means disabled")
	}
	if _, err := New(Config{}); err == nil {
		t.Fatal("New without addresses must fail")
	}
}

// store reads the data block of a set/add and answers; false means the connection died.
func (s *fakeServer) store(conn net.Conn, r *bufio.Reader, f []string) bool {
	n, _ := strconv.Atoi(f[4])
	buf := make([]byte, n+2)
	if _, err := io.ReadFull(r, buf); err != nil {
		return false
	}
	exp, _ := strconv.Atoi(f[3])
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.data[f[1]]; f[0] == "add" && exists {
		reply(conn, "NOT_STORED\r\n")
		return true
	}
	s.data[f[1]] = buf[:n]
	s.exp[f[1]] = exp
	reply(conn, "STORED\r\n")
	return true
}
