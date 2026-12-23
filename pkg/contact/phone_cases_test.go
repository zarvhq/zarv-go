package contact

import (
	"encoding/json"
	"errors"
	"os"
	"testing"
)

// TestPhoneCases runs the canonical cases in testdata/phone-cases.json, the
// contract other languages' implementations are tested against.
func TestPhoneCases(t *testing.T) {
	raw, err := os.ReadFile("testdata/phone-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, Input, Region, E164, Error string
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	codes := map[string]error{
		"needs_region":   ErrNeedsRegion,
		"invalid_region": ErrInvalidRegion,
		"invalid_phone":  ErrInvalidPhone,
	}
	seen := map[string]bool{}
	for _, c := range cases {
		if seen[c.Name] {
			t.Fatalf("duplicate case name %q", c.Name)
		}
		seen[c.Name] = true
		t.Run(c.Name, func(t *testing.T) {
			got, err := ParsePhone(c.Input, c.Region)
			if c.Error == "" {
				if err != nil || got != c.E164 {
					t.Fatalf("ParsePhone(%q, %q) = %q, %v; want %q", c.Input, c.Region, got, err, c.E164)
				}
				return
			}
			want, ok := codes[c.Error]
			if !ok {
				t.Fatalf("unknown error code %q", c.Error)
			}
			if !errors.Is(err, want) || got != "" {
				t.Fatalf("ParsePhone(%q, %q) = %q, %v; want %v", c.Input, c.Region, got, err, want)
			}
		})
	}
}
