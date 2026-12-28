package shortid

import "testing"

func TestNew(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 10000; i++ {
		id := New()
		if !IsValid(id) || seen[id] {
			t.Fatalf("id %q is not a valid id of its own", id)
		}
		seen[id] = true
	}
}

// The vectors are what the SQL of the README answers for the same UUIDs.
func TestEncode(t *testing.T) {
	for want, u := range map[string][16]byte{
		"2222222222222222222222": {},
		"oZEq7ovRbLq6UnGMPwc8B5": {0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
		"2DYiVtsdvNkMNzNqc2vmL6": {0x01, 0x23, 0x45, 0x67, 0x89, 0xab, 0x4c, 0xde, 0x8f, 0x01, 0x23, 0x45, 0x67, 0x89, 0xab, 0xcd},
	} {
		if got := Encode(u); got != want {
			t.Errorf("Encode(%x) = %q, want %q", u, got, want)
		}
	}
}

func TestIsValid(t *testing.T) {
	for s, want := range map[string]bool{
		"mhvXdrZT4jP5T8vBxuvm75":  true,
		"mhvXdrZT4jP5T8vBxuvm7":   false, // short
		"mhvXdrZT4jP5T8vBxuvm755": false, // long
		"mhvXdrZT4jP5T8vBxuvm70":  false, // 0 is not in the alphabet
		"mhvXdrZT4jP5T8vBxuvm7l":  false, // l is not in the alphabet
		"":                        false,
		"657":                     false,
	} {
		if got := IsValid(s); got != want {
			t.Errorf("IsValid(%q) = %v, want %v", s, got, want)
		}
	}
}
