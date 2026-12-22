package cache

import (
	"strings"
	"testing"
)

func TestKeys(t *testing.T) {
	k := NewKeys("orders")
	if got := k.Key("price", "42"); got != "orders:price:42" {
		t.Fatal(got)
	}
	if k.Prefix() != "orders:" || !strings.HasPrefix(k.Key("x"), k.Prefix()) {
		t.Fatal("every key must start with the service prefix")
	}
	// Parts with the separator or whitespace are escaped, and two different parts never meet.
	a, b := k.Key("d", "a:b", "c"), k.Key("d", "a", "b:c")
	if a == b {
		t.Fatalf("different parts collided: %s", a)
	}
	if k.Key("d", "a b") == k.Key("d", "a%20b") {
		t.Fatal("an escaped part must not equal a literal one")
	}
	if strings.ContainsAny(k.Key("d", "has space\n"), " \n") {
		t.Fatal("whitespace must not reach the key")
	}
}

func TestKeysNeedAService(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("an empty service must panic: a key with no owner is a bug")
		}
	}()
	NewKeys(" ")
}

func TestHashedKeepsPersonalDataOutOfTheKey(t *testing.T) {
	if _, err := NewKeys("orders").Hashed("lookup", "12345678901"); err != ErrNoHashKey {
		t.Fatalf("without a hash key: %v", err)
	}
	k := NewKeys("orders", WithHashKey([]byte("pepper")))
	a, err := k.Hashed("lookup", "12345678901")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(a, "12345678901") || !strings.HasPrefix(a, "orders:lookup:") {
		t.Fatalf("the secret must not appear in the key: %s", a)
	}
	if b, _ := k.Hashed("lookup", "12345678901"); a != b {
		t.Fatal("a hashed key must be stable")
	}
	other := NewKeys("orders", WithHashKey([]byte("another")))
	if c, _ := other.Hashed("lookup", "12345678901"); a == c {
		t.Fatal("the hash must depend on the key, so it cannot be reversed by trying every document")
	}
}
